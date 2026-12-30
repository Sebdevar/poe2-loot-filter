// Package site builds the web page, and shows it on this computer.
package site

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Build puts everything a static web host needs in out. It starts from an empty folder.
func Build(root, out string) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.CopyFS(out, os.DirFS(filepath.Join(root, "web"))); err != nil {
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
