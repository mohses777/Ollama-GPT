package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func uiRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.NoRoute(serveUI(fstest.MapFS{
		"index.html":    {Data: []byte("<html>app</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
		"logo.png":      {Data: []byte("png")},
	}))
	return r
}

func get(r http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestUIServesFilesAndFallsBackToTheApp(t *testing.T) {
	r := uiRouter()
	if rec := get(r, "GET", "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "app") {
		t.Fatalf("/: %d %s", rec.Code, rec.Body)
	}
	if rec := get(r, "GET", "/index.html"); rec.Code != 200 {
		t.Fatalf("/index.html: %d", rec.Code)
	}
	if rec := get(r, "GET", "/some/client/route"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "app") {
		t.Fatalf("unknown route should open the app: %d %s", rec.Code, rec.Body)
	}
	js := get(r, "GET", "/assets/app.js")
	if js.Code != 200 || js.Body.String() != "console.log(1)" || !strings.Contains(js.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset: %d %q %q", js.Code, js.Body, js.Header().Get("Cache-Control"))
	}
	if get(r, "GET", "/logo.png").Body.String() != "png" {
		t.Fatal("static file not served")
	}
	if csp := get(r, "GET", "/").Header().Get("Content-Security-Policy"); !strings.Contains(csp, "connect-src 'self'") {
		t.Fatalf("csp = %q", csp)
	}
}

func TestUIDoesNotAnswerForTheAPIOrOtherMethods(t *testing.T) {
	r := uiRouter()
	rec := get(r, "GET", "/api/nothing")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "error") {
		t.Fatalf("unknown API path: %d %s", rec.Code, rec.Body)
	}
	if rec := get(r, "POST", "/anything"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", rec.Code)
	}
}
