package starter

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/Sebdevar/poe2-loot-filter/internal/expect"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

//go:embed preferences.md.tmpl
var preferences string

var preferencesTemplate = template.Must(template.New("preferences").
	Funcs(template.FuncMap{"join": func(values []string) string { return strings.Join(values, ", ") }}).
	Parse(preferences))

// Text writes the filter as one file. It accepts settings that are not complete yet.
func Text(s Settings) (string, error) {
	if err := s.check(); err != nil {
		return "", err
	}
	var parts []string
	for _, section := range rules(s) {
		parts = append(parts, section.text())
	}
	return strings.Join(parts, "\n"), nil
}

// Checked writes the filter as one file, and makes sure that it loads and keeps its promises.
func Checked(s Settings, data *gamedata.Data) (string, error) {
	if err := s.CheckComplete(); err != nil {
		return "", err
	}
	text, err := Text(s)
	if err != nil {
		return "", err
	}
	for _, p := range filter.Lint(text, data) {
		if p.Level == filter.Error {
			return "", fmt.Errorf("the filter would have an error: %s", p.Message)
		}
	}
	failures, err := expect.Check(Expectations(s, data), text, data)
	if err != nil {
		return "", err
	}
	if len(failures) > 0 {
		return "", errors.New("the filter would break a promise: " + failures[0])
	}
	return text, nil
}

// Create writes the filter's sources to a new folder under filters. It never touches an existing one.
func Create(filters string, s Settings, data *gamedata.Data) (string, error) {
	if _, err := Checked(s, data); err != nil {
		return "", err
	}
	files, err := sources(s, data)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filters, s.Name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", err
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func sources(s Settings, data *gamedata.Data) (map[string]string, error) {
	files := map[string]string{}
	for _, section := range rules(s) {
		files[section.file] = section.text()
	}
	var notes strings.Builder
	if err := preferencesTemplate.Execute(&notes, s); err != nil {
		return nil, err
	}
	files["preferences.md"] = notes.String()

	// One case on each line, so changes stay readable.
	var lines []string
	for _, c := range Expectations(s, data) {
		raw, err := json.Marshal(c)
		if err != nil {
			return nil, err
		}
		lines = append(lines, "  "+string(raw))
	}
	files["expect.json"] = "[\n" + strings.Join(lines, ",\n") + "\n]\n"
	return files, nil
}
