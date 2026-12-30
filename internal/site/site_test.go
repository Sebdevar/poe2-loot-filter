package site

import (
	"net/http"
	"net/http/httptest"
	"os"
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
		"/wasm_exec.js": "text/javascript", "/sounds.json": "application/json",
		"/fonts/fonts.css": "text/css", "/fonts/alegreya-sc-500.woff2": "font/woff2", "/fonts/OFL.txt": "text/plain", "/lootfilter.wasm": "application/wasm", "/LICENSE-repoe.txt": "text/plain",
	} {
		answer := httptest.NewRecorder()
		handler(out).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, path, nil))
		if got := answer.Header().Get("Content-Type"); answer.Code != http.StatusOK || !strings.HasPrefix(got, kind) {
			t.Errorf("%s: got %d, %s, want %s", path, answer.Code, got, kind)
		}
	}
}

func TestListSounds(t *testing.T) {
	out := t.TempDir()
	list := func(files ...string) (string, error) {
		if err := os.MkdirAll(filepath.Join(out, "sounds"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if err := os.WriteFile(filepath.Join(out, "sounds", file), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := listSounds(out); err != nil {
			return "", err
		}
		raw, err := os.ReadFile(filepath.Join(out, "sounds.json"))
		return string(raw), err
	}
	if got, err := list(); err != nil || got != "[]" {
		t.Errorf("without sounds: got %s, %v", got, err)
	}
	if got, err := list("10.mp3", "2.mp3", "notes.txt"); err != nil || got != "[2,10]" {
		t.Errorf("got %s, %v", got, err)
	}
	if _, err := list("ding.mp3"); err == nil {
		t.Error("accepted a sound without a number")
	}
}
