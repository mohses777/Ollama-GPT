package api

import (
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ollama-gpt/internal/chat"
	"ollama-gpt/internal/config"
	"ollama-gpt/internal/docs"
	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
	"ollama-gpt/internal/version"
	"ollama-gpt/internal/webui"
)

const (
	maxBody       = 1 << 20
	maxTitleRunes = 200
)

type server struct {
	cfg   config.Config
	store *storage.Store
	llm   llm.Provider
	chat  *chat.Service
}

func New(cfg config.Config, store *storage.Store, provider llm.Provider) http.Handler {
	s := &server{cfg, store, provider, chat.NewService(store, provider, cfg.Model)}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), localOnly)

	g := r.Group("/api")
	g.GET("/health", s.health)
	g.GET("/conversations", s.listConversations)
	g.POST("/conversations", s.createConversation)
	g.GET("/conversations/:id", s.getConversation)
	g.PATCH("/conversations/:id", s.renameConversation)
	g.DELETE("/conversations/:id", s.deleteConversation)
	g.POST("/conversations/:id/messages", s.sendMessage)
	g.DELETE("/conversations", s.deleteAllConversations)
	g.POST("/messages/:id/stop", s.stopMessage)
	g.POST("/attachments", s.uploadAttachment)
	g.GET("/attachments/:id", s.getAttachment)
	g.DELETE("/attachments/:id", s.deleteAttachment)
	g.GET("/models", s.listModels)
	g.PUT("/settings/model", s.setModel)
	g.GET("/system", s.system)
	if ui, ok := webui.Files(); ok {
		r.NoRoute(serveUI(ui))
	}
	return r
}

func localOnly(c *gin.Context) {
	host := c.Request.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	allowed := config.IsLoopback(strings.Trim(host, "[]"))
	if origin := c.GetHeader("Origin"); allowed && origin != "" {
		u, err := url.Parse(origin)
		allowed = err == nil && (u.Host == c.Request.Host ||
			u.Host == "localhost:3000" || u.Host == "127.0.0.1:3000")
	}
	if !allowed {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Requests from other sites are not allowed."})
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-store")
	if c.Request.URL.Path != "/api/attachments" {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
	}
}

func (s *server) health(c *gin.Context) {
	model := s.chat.ActiveModel(c.Request.Context())
	err := s.llm.Check(c.Request.Context(), model)
	out := gin.H{"ready": err == nil, "model": model, "data_dir": s.cfg.DataDir,
		"data_in_onedrive": s.cfg.InOneDrive()}
	if err != nil {
		out["problem"] = err.Error()
	}
	c.JSON(http.StatusOK, out)
}

func (s *server) listConversations(c *gin.Context) {
	list, err := s.store.Conversations(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *server) createConversation(c *gin.Context) {
	conversation, err := s.store.CreateConversation(c.Request.Context(), chat.DefaultTitle)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, conversation)
}

func (s *server) getConversation(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	conversation, err := s.store.Conversation(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	messages, err := s.store.Messages(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"conversation": conversation, "messages": messages})
}

func (s *server) renameConversation(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Title string `json:"title"`
	}
	if !bind(c, &in) {
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len([]rune(in.Title)) > maxTitleRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The title must be between 1 and 200 characters."})
		return
	}
	if err := s.store.RenameConversation(c.Request.Context(), id, in.Title); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *server) deleteConversation(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	s.chat.StopConversation(id)
	if err := s.store.DeleteConversation(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *server) sendMessage(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Content       string  `json:"content"`
		AttachmentIDs []int64 `json:"attachment_ids"`
	}
	if !bind(c, &in) {
		return
	}
	turn, err := s.chat.Start(c.Request.Context(), id, in.Content, in.AttachmentIDs)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("X-Accel-Buffering", "no")
	turn.Run(func(e chat.Event) {
		c.SSEvent(e.Type, e.Data)
		c.Writer.Flush()
	})
}

func (s *server) uploadAttachment(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, docs.MaxSeismicBytes+(1<<20))
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Choose a file to attach (up to 90 MB, 200 MB for CSV, 2 GB for SEG-Y)."})
		return
	}
	defer file.Close()
	if docs.IsSeismic(header.Filename) {
		attachment, err := s.chat.Docs().UploadSeismic(c.Request.Context(), filepath.Base(header.Filename), file, header.Size)
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusAccepted, attachment)
		return
	}
	limit := docs.MaxBytesFor(header.Filename)
	if header.Size > int64(limit) {
		fail(c, docs.ErrTooBig)
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The file could not be read."})
		return
	}
	attachment, err := s.chat.Docs().Upload(c.Request.Context(), filepath.Base(header.Filename), data)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, attachment)
}

func (s *server) getAttachment(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	a, err := s.store.Attachment(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s.chat.Docs().Describe(a))
}

func (s *server) deleteAttachment(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := s.store.DeleteUnsentAttachment(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *server) stopMessage(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if !s.chat.Stop(id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "That answer is not being generated."})
		return
	}
	c.Status(http.StatusNoContent)
}

func chatModels(all []llm.ModelInfo) []llm.ModelInfo {
	list := []llm.ModelInfo{}
	for _, m := range all {
		if !strings.Contains(strings.ToLower(m.Name), "embed") {
			list = append(list, m)
		}
	}
	return list
}

func (s *server) listModels(c *gin.Context) {
	all, err := s.llm.Models(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"models": chatModels(all),
		"active": s.chat.ActiveModel(c.Request.Context()),
	})
}

func (s *server) setModel(c *gin.Context) {
	var in struct {
		Model string `json:"model"`
	}
	if !bind(c, &in) {
		return
	}
	all, err := s.llm.Models(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	found := false
	for _, m := range chatModels(all) {
		found = found || m.Name == in.Model
	}
	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"error": "That model is not installed."})
		return
	}
	if err := s.store.SetSetting(c.Request.Context(), chat.ModelSetting, in.Model); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *server) system(c *gin.Context) {
	stats, err := s.store.Stats(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"version":          version.Version,
		"data_dir":         s.cfg.DataDir,
		"data_bytes":       dirSize(s.cfg.DataDir),
		"conversations":    stats.Conversations,
		"messages":         stats.Messages,
		"ollama_url":       s.cfg.OllamaURL,
		"data_in_onedrive": s.cfg.InOneDrive(),
	})
}

func (s *server) deleteAllConversations(c *gin.Context) {
	s.chat.StopAll()
	if err := s.store.DeleteAllConversations(c.Request.Context()); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func dirSize(dir string) int64 {
	var total int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "webview" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "app.log" || d.Name() == "app.ico" {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID."})
		return 0, false
	}
	return id, true
}

func bind(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		code, msg := http.StatusBadRequest, "The request is not valid JSON."
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			code, msg = http.StatusRequestEntityTooLarge, "The request is too large."
		}
		c.JSON(code, gin.H{"error": msg})
		return false
	}
	return true
}

func fail(c *gin.Context, err error) {
	code, msg := http.StatusInternalServerError, "Something went wrong. See the server log."
	switch {
	case errors.Is(err, storage.ErrNotFound):
		code, msg = http.StatusNotFound, "Not found."
	case errors.Is(err, chat.ErrEmpty):
		code, msg = http.StatusBadRequest, err.Error()
	case errors.Is(err, chat.ErrTooLong):
		code, msg = http.StatusRequestEntityTooLarge, err.Error()
	case errors.Is(err, docs.ErrTooBig), errors.Is(err, docs.ErrTooBigSeismic):
		code, msg = http.StatusRequestEntityTooLarge, err.Error()
	case docs.IsUserError(err), errors.Is(err, chat.ErrAttach):
		code, msg = http.StatusBadRequest, err.Error()
	case errors.Is(err, chat.ErrBusy):
		code, msg = http.StatusConflict, err.Error()
	case errors.Is(err, llm.ErrUnavailable):
		code, msg = http.StatusServiceUnavailable, err.Error()
	case errors.Is(err, llm.ErrModelMissing), errors.Is(err, llm.ErrNotLocal):
		code, msg = http.StatusBadRequest, err.Error()
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	}
	c.JSON(code, gin.H{"error": msg})
}

const uiPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; frame-src 'self'; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'"

func serveUI(ui fs.FS) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/api" || strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Not found."})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+c.Request.URL.Path), "/")
		file, err := ui.Open(name)
		if err == nil {
			if info, serr := file.Stat(); serr != nil || info.IsDir() {
				file.Close()
				err = fs.ErrNotExist
			}
		}
		if err != nil {
			name = "index.html"
			if file, err = ui.Open(name); err != nil {
				c.Status(http.StatusNotFound)
				return
			}
		}
		defer file.Close()
		reader, ok := file.(io.ReadSeeker)
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Header("Content-Security-Policy", uiPolicy)
		if strings.HasPrefix(name, "assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeContent(c.Writer, c.Request, name, time.Time{}, reader)
	}
}
