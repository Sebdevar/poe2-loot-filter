package site

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildAndServe(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	if err := Build("../..", out); err != nil {
		t.Fatal(err)
	}
	for path, kind := range map[string]string{
		"/": "text/html", "/app.js": "text/javascript", "/editor.js": "text/javascript", "/style.css": "text/css", "/grain.svg": "image/svg",
		"/wasm_exec.js": "text/javascript", "/lootfilter.wasm": "application/wasm", "/LICENSE-repoe.txt": "text/plain",
	} {
		answer := httptest.NewRecorder()
		handler(out).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, path, nil))
		if got := answer.Header().Get("Content-Type"); answer.Code != http.StatusOK || !strings.HasPrefix(got, kind) {
			t.Errorf("%s: got %d, %s, want %s", path, answer.Code, got, kind)
		}
	}
}
