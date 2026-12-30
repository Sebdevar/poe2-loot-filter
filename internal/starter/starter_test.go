package starter

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/look"
	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
	"github.com/Sebdevar/poe2-loot-filter/internal/workspace"
)

func load(t *testing.T) *gamedata.Data {
	t.Helper()
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func color(t *testing.T, text string) palette.Color {
	t.Helper()
	c, err := theme.ParseAccent(text)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func witch(t *testing.T) Settings {
	return Settings{Name: "trial", Gear: []string{"Wands", "Foci"}, Defences: []string{"energy-shield"},
		Hide: HideWhiteAndOffBuild, Icon: "Moon", Theme: theme.Theme{Accent: color(t, "red")}}
}

// Every combination must build, which also checks its own expectations.
func TestCreateBuilds(t *testing.T) {
	data := load(t)
	tests := map[string]func(*Settings){
		"caster":       func(*Settings) {},
		"hide white":   func(s *Settings) { s.Hide = HideWhite },
		"hide nothing": func(s *Settings) { s.Hide = HideNothing },
		"all defences": func(s *Settings) { s.Defences = Defences },
		"all gear":     func(s *Settings) { s.Gear = GearClasses },
		"own colours": func(s *Settings) {
			s.Theme.Accent = color(t, "#7b2cbf")
			s.Theme.Text = map[string]palette.Color{theme.Rare: color(t, "#ff9ad5")}
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, filters := witch(t), t.TempDir()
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
		"no defences":      func(s *Settings) { s.Defences = nil },
		"unknown gear":     func(s *Settings) { s.Gear = []string{"Flails"} },
		"unknown defence":  func(s *Settings) { s.Defences = []string{"luck"} },
		"repeated defence": func(s *Settings) { s.Defences = []string{"armour", "armour"} },
		"unknown hide":     func(s *Settings) { s.Hide = "all" },
		"unknown icon":     func(s *Settings) { s.Icon = "Skull" },
		"unknown text":     func(s *Settings) { s.Theme.Text = map[string]palette.Color{"mud": {}} },
	} {
		t.Run(name, func(t *testing.T) {
			s, filters := witch(t), t.TempDir()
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

// Whatever the rarity, gear carries the accent exactly when the build can use it.
func TestAccentMeansTheBuild(t *testing.T) {
	data := load(t)
	draw := func(accent string, item filter.Item) look.Label {
		s := witch(t)
		s.Hide = HideNothing
		s.Theme.Accent = color(t, accent)
		return label(t, s, item, data)
	}
	for _, rarity := range []string{"Magic", "Rare", "Unique"} {
		for base, build := range map[string]bool{
			firstOfClass(data, "Wands"):                 true,
			firstArmour(data, "Boots", "energy-shield"): true,
			firstOfClass(data, "Bows"):                  false,
			firstArmour(data, "Boots", "armour"):        false,
		} {
			item := filter.Item{"BaseType": base, "Rarity": rarity}
			if got := draw("red", item) != draw("purple", item); got != build {
				t.Errorf("%s %s: accent %v, want %v", rarity, base, got, build)
			}
		}
	}
}

// Labels must stay readable in every accent, on dark ground and on sand.
func TestContrast(t *testing.T) {
	data := load(t)
	accents := []string{"#000000", "#ffffff", "#808080", "#ffff00", "#eddede", "#33cc33", "#0000ff", "#301860"}
	for _, a := range theme.Accents {
		accents = append(accents, a.Name)
	}
	for _, accent := range accents {
		t.Run(accent, func(t *testing.T) {
			t.Parallel()
			s := witch(t)
			s.Defences = []string{"energy-shield", "evasion"}
			s.Theme.Accent = color(t, accent)
			for _, sample := range Samples(s, data) {
				drawn := label(t, s, sample.Item, data)
				for _, ground := range []palette.Color{rgb(60, 50, 35), rgb(140, 115, 78)} {
					behind := drawn.Background.Over(ground, drawn.Background.Alpha)
					if ratio := palette.Contrast(drawn.Text.Color, behind); ratio < 4.5 {
						t.Errorf("%s has a contrast of only %.1f", sample.Caption, ratio)
					}
				}
			}
		})
	}
}

func label(t *testing.T, s Settings, item filter.Item, data *gamedata.Data) look.Label {
	t.Helper()
	text, err := Text(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := filter.Explain(text, item, data)
	if err != nil {
		t.Fatal(err)
	}
	return look.Of(got.Styles, item["Rarity"], "")
}

// The samples must show every rule, or the preview keeps something from the player.
func TestSamplesReachEveryLook(t *testing.T) {
	data := load(t)
	s := witch(t)
	s.Defences = []string{"energy-shield", "evasion"}
	text, err := Text(s)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[look.Label]bool{}
	for _, sample := range Samples(s, data) {
		got, err := filter.Explain(text, sample.Item, data)
		if err != nil {
			t.Fatal(err)
		}
		seen[look.Of(got.Styles, "", "")] = true
	}
	for _, section := range rules(s) {
		for _, b := range section.blocks {
			styles := filter.Parse(b.text()).Blocks[0].Styles(data)
			// Magic items with sockets or quality look like the white ones, with blue text.
			if !b.hide && !seen[look.Of(styles, "", "")] && !slices.Contains(b.when, "Rarity Magic") {
				t.Errorf("no sample shows: %s", b.comment)
			}
		}
	}
}

func TestSamplesWithoutChoices(t *testing.T) {
	data := load(t)
	s := witch(t)
	for name, change := range map[string]func(){
		"nothing chosen":    func() { s.Gear, s.Defences = nil, nil },
		"only armour":       func() { s.Gear, s.Defences = nil, []string{"armour"} },
		"everything chosen": func() { s.Gear, s.Defences = GearClasses, Defences },
	} {
		change()
		if len(Samples(s, data)) < 8 {
			t.Errorf("%s: too few samples", name)
		}
		if _, err := Text(s); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
