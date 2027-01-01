package site

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// address is where players find the page. Search engines and chats need it written out.
const address = "https://poe2itemfilter.com/"

func TestBuildAndServe(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	if err := Build("../..", out); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	folder := regexp.MustCompile(`files-[0-9a-f]{12}/`).FindString(string(page))
	for _, reference := range regexp.MustCompile(`(?:src|href)="([^"]*)"`).FindAllStringSubmatch(string(page), -1) {
		if target := reference[1]; target != address && target != "icon.svg" && (folder == "" || !strings.HasPrefix(target, folder)) {
			t.Errorf("%s: browsers could mix it with files from another build", target)
		}
	}
	for path, kind := range map[string]string{
		"": "text/html", "/app.js": "text/javascript", "/editor.js": "text/javascript", "/style.css": "text/css", "/grain.svg": "image/svg",
		"/wasm_exec.js": "text/javascript", "/sounds.json": "application/json",
		"/fonts/fonts.css": "text/css", "/fonts/alegreya-sc-500.woff2": "font/woff2", "/fonts/OFL.txt": "text/plain", "/lootfilter.wasm": "application/wasm", "/LICENSE-repoe.txt": "text/plain",
	} {
		answer := httptest.NewRecorder()
		if path != "" {
			path = "/" + folder + path[1:]
		}
		handler(out).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/"+strings.TrimPrefix(path, "/"), nil))
		if got := answer.Header().Get("Content-Type"); answer.Code != http.StatusOK || !strings.HasPrefix(got, kind) {
			t.Errorf("%s: got %d, %s, want %s", path, answer.Code, got, kind)
		}
	}
	checkFixedFiles(t, out, string(page))
}

// checkFixedFiles makes sure that what the page and the files for search engines point to is there.
func checkFixedFiles(t *testing.T, out, page string) {
	t.Helper()
	all := page
	for _, name := range []string{"robots.txt", "sitemap.xml", "icon.svg"} {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		all += string(raw)
	}
	pointers := regexp.MustCompile(regexp.QuoteMeta(address)+"[a-z.]*").FindAllString(all, -1)
	if len(pointers) < 5 {
		t.Errorf("only %d addresses: %q", len(pointers), pointers)
	}
	for _, pointer := range pointers {
		name := strings.TrimPrefix(pointer, address)
		if name == "" {
			name = "index.html"
		}
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("%s is not there", pointer)
		}
	}
	if inside, _ := filepath.Glob(filepath.Join(out, "files-*", "root")); len(inside) > 0 {
		t.Error("the files for fixed addresses are there twice")
	}
}

func TestFingerprint(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		version, err := fingerprint(dir)
		if err != nil {
			t.Fatal(err)
		}
		return version
	}
	first := write("app.js", "one")
	if again := write("app.js", "one"); again != first {
		t.Error("the same files got another name")
	}
	if changed := write("app.js", "two"); changed == first {
		t.Error("a changed file kept the name")
	}
	if write("app.js", "one"); write("new.js", "") == first {
		t.Error("a new file kept the name")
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
