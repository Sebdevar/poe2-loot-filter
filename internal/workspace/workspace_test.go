package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// setup writes a small filter source and returns its folder, an output folder and the game data.
func setup(t *testing.T, files map[string]string) (source, dist string, data *gamedata.Data) {
	t.Helper()
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	source = filepath.Join(dir, "mine")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		write(t, filepath.Join(source, name), text)
	}
	return source, filepath.Join(dir, "dist"), data
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	showOrb   = "Show\r\nBaseType == \"Exalted Orb\"\r\n"
	expectOrb = `[{"item": {"BaseType": "Exalted Orb", "AreaLevel": 70}, "expect": "Show"}]`
)

func TestBuildAndInstall(t *testing.T) {
	source, dist, data := setup(t, map[string]string{
		"20-hide.filter": "Hide\n", "10-show.filter": showOrb, "expect.json": expectOrb,
	})
	result, err := Build(source, dist, data)
	if err != nil || result.Path == "" {
		t.Fatalf("got %+v, %v", result, err)
	}
	raw, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Index(text, "10-show") > strings.Index(text, "20-hide") || strings.Contains(text, "\r") {
		t.Errorf("wrong order or line endings:\n%s", text)
	}

	game := t.TempDir()
	for range 2 { // replacing our own file is fine
		if _, err := Install(result.Path, game); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(game, "mine.filter")
	write(t, target, "Show\n")
	if _, err := Install(result.Path, game); err == nil {
		t.Error("replaced a file made by someone else")
	}
	if raw, _ := os.ReadFile(target); string(raw) != "Show\n" {
		t.Error("the other file was changed")
	}
	if _, err := Install(result.Path, filepath.Join(game, "missing")); err == nil {
		t.Error("installed into a missing folder")
	}
}

func TestBuildWritesNothingWhenSomethingIsWrong(t *testing.T) {
	tests := map[string]map[string]string{
		"no sources":         {},
		"lint error":         {"10.filter": "Show\nSetFontSize 99\n"},
		"failed expectation": {"10.filter": "Hide\n", "expect.json": expectOrb},
		"bad expectation":    {"10.filter": showOrb, "expect.json": strings.Replace(expectOrb, "Show", "Shown", 1)},
		"broken json":        {"10.filter": showOrb, "expect.json": "["},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			source, dist, data := setup(t, files)
			result, err := Build(source, dist, data)
			if result.Path != "" || err == nil && len(result.Problems)+len(result.Failures) == 0 {
				t.Errorf("got %+v, %v", result, err)
			}
			if _, err := os.Stat(dist); err == nil {
				t.Error("something was written")
			}
		})
	}
}
