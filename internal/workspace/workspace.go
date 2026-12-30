// Package workspace builds the filters in filters/ and installs them in the game folder.
package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/expect"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

const marker = "# Built by poe2-loot-filter. Do not edit: change filters/"

// Root finds the workspace folder, starting from the current directory and going up.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "data", "syntax.json")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("run this inside the poe2-loot-filter folder")
		}
		dir = parent
	}
}

// GameDir is where the game looks for filters.
func GameDir() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Documents", "My Games", "Path of Exile 2"), err
}

// Result is the outcome of a build. Path is empty when nothing was written.
type Result struct {
	Path     string
	Problems []filter.Problem
	Failures []string // expectations that did not hold
}

// Build joins source/*.filter in name order into dist. It writes only when the
// result has no errors and meets every expectation in source/expect.json.
func Build(source, dist string, data *gamedata.Data) (Result, error) {
	text, err := join(source, data.Version)
	if err != nil {
		return Result{}, err
	}
	result := Result{Problems: filter.Lint(text, data)}
	if filter.HasErrors(result.Problems) {
		return result, nil
	}
	result.Failures, err = checkExpectations(filepath.Join(source, "expect.json"), text, data)
	if err != nil || len(result.Failures) > 0 {
		return result, err
	}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return result, err
	}
	path := filepath.Join(dist, filepath.Base(source)+".filter")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return result, err
	}
	result.Path = path
	return result, nil
}

func join(source, version string) (string, error) {
	parts, err := filepath.Glob(filepath.Join(source, "*.filter"))
	if err != nil {
		return "", err
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("no .filter files in %s", source)
	}
	slices.Sort(parts)
	var out strings.Builder
	fmt.Fprintf(&out, "%s%s/ and rebuild.\n# Checked against game data %s\n", marker, filepath.Base(source), version)
	for _, part := range parts {
		text, err := ReadFilter(part)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "\n# ---- %s ----\n%s\n", filepath.Base(part), strings.TrimSpace(text))
	}
	return out.String(), nil
}

// ReadFilter reads a filter with plain line endings and no byte order mark.
func ReadFilter(path string) (string, error) {
	raw, err := os.ReadFile(path)
	text := strings.TrimPrefix(string(raw), "\ufeff")
	return strings.ReplaceAll(text, "\r\n", "\n"), err
}

func checkExpectations(path, text string, data *gamedata.Data) ([]string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cases []expect.Case
	if err := json.Unmarshal(raw, &cases); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	failures, err := expect.Check(cases, text, data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return failures, nil
}

// Install copies a built filter to gameDir. It never replaces a file it did not make.
func Install(built, gameDir string) (string, error) {
	if info, err := os.Stat(gameDir); err != nil || !info.IsDir() {
		return "", fmt.Errorf("game folder not found: %s", gameDir)
	}
	text, err := os.ReadFile(built)
	if err != nil {
		return "", err
	}
	target := filepath.Join(gameDir, filepath.Base(built))
	existing, err := os.ReadFile(target)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return "", err
	case !strings.HasPrefix(string(existing), marker):
		return "", fmt.Errorf("%s was not made by this tool; rename one of them first", target)
	}
	return target, os.WriteFile(target, text, 0o644)
}
