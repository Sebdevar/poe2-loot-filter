package starter

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/workspace"
)

func load(t *testing.T) *gamedata.Data {
	t.Helper()
	data, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func witch() Settings {
	return Settings{Name: "trial", Gear: []string{"Wands", "Foci"}, Defences: []string{"energy-shield"},
		Hide: "white-and-offbuild", Accent: Accents[0], Icon: "Moon"}
}

// Every combination must build, which also checks its own expectations.
func TestCreateBuilds(t *testing.T) {
	data := load(t)
	tests := map[string]func(*Settings){
		"caster":         func(*Settings) {},
		"hide white":     func(s *Settings) { s.Hide = "white" },
		"hide nothing":   func(s *Settings) { s.Hide = "nothing" },
		"all defences":   func(s *Settings) { s.Defences = Defences },
		"all gear":       func(s *Settings) { s.Gear = GearClasses },
		"accent by code": func(s *Settings) { s.Accent, _ = ParseAccent("#7b2cbf") },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, filters := witch(), t.TempDir()
			change(&s)
			dir, err := Create(filters, s, data)
			if err != nil {
				t.Fatal(err)
			}
			result, err := workspace.Build(dir, filepath.Join(filters, "dist"), data)
			if err != nil || len(result.Problems) > 0 || len(result.Failures) > 0 {
				t.Fatalf("error %v, problems %v, failures %v", err, result.Problems, result.Failures)
			}
			if _, err := Create(filters, s, data); err == nil {
				t.Error("overwrote an existing filter")
			}
		})
	}
}

func TestCreateRefusesBadSettings(t *testing.T) {
	data := load(t)
	for name, change := range map[string]func(*Settings){
		"path in the name": func(s *Settings) { s.Name = "../escape" },
		"no gear":          func(s *Settings) { s.Gear = nil },
		"unknown gear":     func(s *Settings) { s.Gear = []string{"Flails"} },
		"unknown defence":  func(s *Settings) { s.Defences = []string{"luck"} },
		"repeated defence": func(s *Settings) { s.Defences = []string{"armour", "armour"} },
		"unknown hide":     func(s *Settings) { s.Hide = "all" },
		"unknown icon":     func(s *Settings) { s.Icon = "Skull" },
	} {
		t.Run(name, func(t *testing.T) {
			s, filters := witch(), t.TempDir()
			change(&s)
			if _, err := Create(filters, s, data); err == nil {
				t.Error("accepted")
			}
			if left, _ := os.ReadDir(filters); len(left) > 0 {
				t.Error("left files behind")
			}
		})
	}
}

func TestClassesExist(t *testing.T) {
	data := load(t)
	for _, class := range slices.Concat(GearClasses, armourClasses) {
		if !slices.Contains(data.Classes, class) {
			t.Errorf("%s is not a class", class)
		}
	}
}

func TestParseAccent(t *testing.T) {
	for text, game := range map[string]string{"Purple": "Purple", "#7b2cbf": "Purple", "#1060d0": "Blue", "#ff0000": "Red"} {
		if got, err := ParseAccent(text); err != nil || got.Game != game {
			t.Errorf("%s: got %+v, %v, want %s", text, got, err, game)
		}
	}
	for _, text := range []string{"", "mud", "7b2cbf", "#12345", "#808080", "#gggggg"} {
		if _, err := ParseAccent(text); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}

func TestRedKeepsTheTunedColours(t *testing.T) {
	if got := Accents[0].shade(214, 40, 44); got != "214 40 44" {
		t.Error("got", got)
	}
}

// Labels must stay readable in every accent. 4.5 is the usual minimum for text.
func TestContrast(t *testing.T) {
	data := load(t)
	pattern := regexp.MustCompile(`SetTextColor (.*)\n(?:.*\n)?\s+SetBackgroundColor (.*)`)
	for _, accent := range Accents {
		s := witch()
		s.Accent = accent
		text, err := Text(s, data)
		if err != nil {
			t.Fatal(err)
		}
		pairs := pattern.FindAllStringSubmatch(text, -1)
		if len(pairs) < 5 {
			t.Fatalf("found only %d labels", len(pairs))
		}
		for _, pair := range pairs {
			a, b := luminance(rgb(t, pair[1])), luminance(rgb(t, pair[2]))
			if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < 4.5 {
				t.Errorf("%s: %s on %s has a contrast of only %.1f", accent.Name, pair[1], pair[2], ratio)
			}
		}
	}
}

func rgb(t *testing.T, value string) (c [3]float64) {
	t.Helper()
	for i, part := range strings.Fields(value)[:3] {
		n, err := strconv.Atoi(part)
		if err != nil {
			t.Fatal(err)
		}
		c[i] = float64(n)
	}
	return c
}
