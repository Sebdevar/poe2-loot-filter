// Package site builds the web page, and shows it on this computer.
package site

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Build puts everything a static web host needs in out. It starts from an empty folder.
//
// Browsers keep files for a while, each on its own. So everything except index.html goes into a
// folder named after the contents: after an update, a page can only load the files it was built with.
func Build(root, site string) error {
	if err := os.RemoveAll(site); err != nil {
		return err
	}
	files := filepath.Join(site, "files")
	if err := addFiles(root, files); err != nil {
		return err
	}
	index, err := os.ReadFile(filepath.Join(files, "index.html"))
	if err != nil {
		return err
	}
	version, err := fingerprint(files)
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(files, "index.html")); err != nil {
		return err
	}
	// What others look for at a fixed address, such as the sitemap, cannot be in that folder.
	if err := os.CopyFS(site, os.DirFS(filepath.Join(files, "root"))); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(files, "root")); err != nil {
		return err
	}
	if err := os.Rename(files, files+"-"+version); err != nil {
		return err
	}
	page := strings.ReplaceAll(string(index), `="files/`, `="files-`+version+`/`)
	return os.WriteFile(filepath.Join(site, "index.html"), []byte(page), 0o644)
}

// fingerprint is different whenever any file in the folder is.
func fingerprint(dir string) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(filepath.Join(dir, path))
		fmt.Fprintf(sum, "%s %d\n", path, len(raw))
		sum.Write(raw)
		return err
	})
	return hex.EncodeToString(sum.Sum(nil))[:12], err
}

// addFiles puts the page, the engine and the licenses in out.
func addFiles(root, out string) error {
	if err := os.CopyFS(out, os.DirFS(filepath.Join(root, "web"))); err != nil {
		return err
	}
	if err := listSounds(out); err != nil {
		return err
	}
	compile := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(out, "lootfilter.wasm"), "./cmd/lootfilter-web")
	compile.Dir, compile.Env = root, append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if message, err := compile.CombinedOutput(); err != nil {
		return fmt.Errorf("compiling the engine: %w\n%s", err, message)
	}
	goRoot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	for from, to := range map[string]string{
		filepath.Join(strings.TrimSpace(string(goRoot)), "lib", "wasm", "wasm_exec.js"): "wasm_exec.js",
		filepath.Join(root, "data", "LICENSE-repoe.txt"):                                "LICENSE-repoe.txt",
	} {
		raw, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, to), raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// listSounds writes sounds.json, which tells the page what it can play: the N of every sounds/N.mp3.
// The page works without any.
func listSounds(out string) error {
	files, err := filepath.Glob(filepath.Join(out, "sounds", "*.mp3"))
	if err != nil {
		return err
	}
	ids := []int{}
	for _, file := range files {
		id, err := strconv.Atoi(strings.TrimSuffix(filepath.Base(file), ".mp3"))
		if err != nil {
			return fmt.Errorf("a sound file must be named after its number: %s", filepath.Base(file))
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	raw, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "sounds.json"), raw, 0o644)
}

// Serve shows the folder at an address like 127.0.0.1:8791 until it is stopped.
func Serve(address, dir string) error {
	server := &http.Server{Addr: address, Handler: handler(dir), ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}

func handler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "text/javascript") // Windows can be set up to say otherwise
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
}
