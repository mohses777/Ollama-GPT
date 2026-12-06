package storage

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"strings"
)

const (
	AttachProcessing = "processing"
	AttachReady      = "ready"
	AttachError      = "error"
)

type Attachment struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Size      int64  `json:"size"`
	Pages     int    `json:"pages,omitempty"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	MessageID int64  `json:"message_id,omitempty"`
	CreatedAt int64  `json:"created_at"`

	Done  int    `json:"done,omitempty"`
	Total int    `json:"total,omitempty"`
	Note  string `json:"note,omitempty"`
}

type Source struct {
	N    int    `json:"n"`
	Name string `json:"name"`
	Page int    `json:"page,omitempty"`
	Text string `json:"text"`
}

type Chunk struct {
	ID           int64
	AttachmentID int64
	Name         string
	Page         int
	Order        int
	Text         string
	Embedding    []float32
}

func encodeVector(v []float32) []byte {
	if len(v) == 0 {
		return nil
	}
	b := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(f))
	}
	return b
}

func decodeVector(b []byte) []float32 {
	if len(b) == 0 || len(b)%4 != 0 {
		return nil
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return v
}

func (s *Store) CreateAttachment(ctx context.Context, name, kind string, size int64) (Attachment, error) {
	a := Attachment{Name: name, Kind: kind, Size: size, Status: AttachProcessing, CreatedAt: now()}
	res, err := s.db.ExecContext(ctx, `INSERT INTO attachments(name, kind, size, status, created_at)
		VALUES (?, ?, ?, ?, ?)`, a.Name, a.Kind, a.Size, a.Status, a.CreatedAt)
	if err != nil {
		return a, err
	}
	a.ID, err = res.LastInsertId()
	return a, err
}

func (s *Store) FinishAttachment(ctx context.Context, id int64, pages int, chunks []Chunk) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := affected(tx.ExecContext(ctx, `UPDATE attachments SET status = ?, pages = ?, error = '' WHERE id = ?`,
		AttachReady, pages, id)); err != nil {
		return err
	}
	for i, c := range chunks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks(attachment_id, page, ord, text, embedding)
			VALUES (?, ?, ?, ?, ?)`, id, c.Page, i, c.Text, encodeVector(c.Embedding)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) FailAttachment(ctx context.Context, id int64, reason string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE attachments SET status = ?, error = ? WHERE id = ?`,
		AttachError, reason, id))
}

func (s *Store) Attachment(ctx context.Context, id int64) (Attachment, error) {
	var a Attachment
	var message sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT id, name, kind, size, pages, status, error, message_id, created_at
		FROM attachments WHERE id = ?`, id).
		Scan(&a.ID, &a.Name, &a.Kind, &a.Size, &a.Pages, &a.Status, &a.Error, &message, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	a.MessageID = message.Int64
	return a, err
}

func (s *Store) DeleteUnsentAttachment(ctx context.Context, id int64) error {
	return affected(s.db.ExecContext(ctx, `DELETE FROM attachments WHERE id = ? AND message_id IS NULL`, id))
}

func (s *Store) LinkAttachments(ctx context.Context, conversationID, messageID int64, ids []int64) error {
	for _, id := range ids {
		if err := affected(s.db.ExecContext(ctx, `UPDATE attachments SET conversation_id = ?, message_id = ?
			WHERE id = ? AND message_id IS NULL AND status = ?`, conversationID, messageID, id, AttachReady)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ConversationChunks(ctx context.Context, conversationID int64) ([]Chunk, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.attachment_id, a.name, c.page, c.ord, c.text, c.embedding
		FROM chunks c JOIN attachments a ON a.id = c.attachment_id
		WHERE a.conversation_id = ? ORDER BY a.id, c.ord`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Chunk
	for rows.Next() {
		var c Chunk
		var raw []byte
		if err := rows.Scan(&c.ID, &c.AttachmentID, &c.Name, &c.Page, &c.Order, &c.Text, &raw); err != nil {
			return nil, err
		}
		c.Embedding = decodeVector(raw)
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) SetSources(ctx context.Context, messageID int64, sources []Source) error {
	if len(sources) == 0 {
		return nil
	}
	raw, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	return affected(s.db.ExecContext(ctx, `UPDATE messages SET sources = ? WHERE id = ?`, string(raw), messageID))
}

func (s *Store) attachmentsByMessage(ctx context.Context, conversationID int64) (map[int64][]Attachment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, kind, size, pages, status, error, message_id, created_at
		FROM attachments WHERE conversation_id = ? AND message_id IS NOT NULL ORDER BY id`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]Attachment{}
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.Name, &a.Kind, &a.Size, &a.Pages, &a.Status, &a.Error, &a.MessageID, &a.CreatedAt); err != nil {
			return nil, err
		}
		out[a.MessageID] = append(out[a.MessageID], a)
	}
	return out, rows.Err()
}

func parseSources(raw string) []Source {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var list []Source
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	return list
}

func (s *Store) DropUnsentAttachments(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM attachments WHERE message_id IS NULL`)
	return err
}
