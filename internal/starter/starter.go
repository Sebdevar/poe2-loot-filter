// Package starter writes the first version of a filter from a few answers:
// gear, defences, how much to hide and an accent colour.
package starter

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

//go:embed template
var templates embed.FS

// Settings are the answers a starter filter is made from.
type Settings struct {
	Name     string
	Gear     []string // weapon and off-hand classes for the build
	Defences []string // the goal first, then the ones that are also fine
	Hide     string   // one of HideLevels
	Accent   Accent
	Icon     string // minimap shape for the build's rares
}

// HideLevels are the choices for Settings.Hide, from most to least hidden.
// They only concern gear without sockets or quality.
var HideLevels = []string{"white-and-offbuild", "white", "nothing"}

// Defences are the choices for Settings.Defences.
var Defences = []string{
	"armour", "evasion", "energy-shield", "armour+evasion", "armour+energy-shield", "evasion+energy-shield",
}

// GearClasses are the weapon and off-hand classes that drop today. The game data also
// has flails, claws and axes, which are not released. A starter filter shows them.
var GearClasses = []string{
	"Bucklers", "Tower Shields", "Crest Shields", "Targes", "Foci", "Quivers",
	"Bows", "Crossbows", "Daggers", "One Hand Maces", "One Hand Swords", "Quarterstaves", "Sceptres",
	"Spears", "Staves", "Talismans", "Traps", "Two Hand Maces", "Two Hand Swords", "Wands",
}

var armourClasses = []string{"Body Armours", "Helmets", "Gloves", "Boots"}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (s Settings) check() error {
	if !validName.MatchString(s.Name) {
		return fmt.Errorf("invalid name %q: use lower case letters, digits and hyphens", s.Name)
	}
	if len(s.Gear) == 0 || len(s.Defences) == 0 {
		return errors.New("a starter filter needs at least one gear class and one defence")
	}
	for _, c := range []struct {
		label         string
		given, choice []string
	}{
		{"gear class", s.Gear, GearClasses},
		{"defence", s.Defences, Defences},
		{"hide level", []string{s.Hide}, HideLevels},
	} {
		for i, value := range c.given {
			if !slices.Contains(c.choice, value) {
				return fmt.Errorf("unknown %s %q, choose from: %s", c.label, value, strings.Join(c.choice, ", "))
			}
			if slices.Contains(c.given[:i], value) {
				return fmt.Errorf("%s %q is listed twice", c.label, value)
			}
		}
	}
	return nil
}

// Files renders the starter filter: file names and their content.
func Files(s Settings, data *gamedata.Data) (map[string]string, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	funcs := template.FuncMap{
		"quote":  quote,
		"join":   func(values []string) string { return strings.Join(values, ", ") },
		"needs":  needs,
		"accent": s.Accent.shade,
	}
	parsed, err := template.New("").Funcs(funcs).ParseFS(templates, "template/*")
	if err != nil {
		return nil, err
	}
	view := struct {
		Settings
		Armour, AllGear []string
	}{s, armourClasses, slices.Concat(armourClasses, GearClasses)}
	files := map[string]string{}
	for _, t := range parsed.Templates() {
		if t.Name() == "" {
			continue
		}
		var out strings.Builder
		if err := t.Execute(&out, view); err != nil {
			return nil, err
		}
		files[strings.TrimSuffix(t.Name(), ".tmpl")] = out.String()
	}
	files["expect.json"], err = expectations(s, data)
	return files, err
}

// Text renders the starter filter as one filter file.
func Text(s Settings, data *gamedata.Data) (string, error) {
	files, err := Files(s, data)
	if err != nil {
		return "", err
	}
	var names []string
	for name := range files {
		if strings.HasSuffix(name, ".filter") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var out strings.Builder
	for _, name := range names {
		out.WriteString(files[name] + "\n")
	}
	return out.String(), nil
}

// Create writes the starter filter to a new folder under filters. It never touches an existing one.
func Create(filters string, s Settings, data *gamedata.Data) (string, error) {
	files, err := Files(s, data)
	if err != nil {
		return "", err
	}
	text, err := Text(s, data)
	if err != nil {
		return "", err
	}
	for _, p := range filter.Lint(text, data) {
		if p.Level == filter.Error {
			return "", fmt.Errorf("nothing written, the filter would have an error: %s", p.Message)
		}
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

func quote(values []string) string {
	return `"` + strings.Join(values, `" "`) + `"`
}

// needs turns a defence like armour+evasion into conditions. Defences that are not named must be zero.
func needs(defence string) string {
	has := strings.Split(defence, "+")
	lines := make([]string, 0, 3)
	for _, d := range []struct{ name, condition string }{
		{"armour", "BaseArmour"}, {"evasion", "BaseEvasion"}, {"energy-shield", "BaseEnergyShield"},
	} {
		value := "0"
		if slices.Contains(has, d.name) {
			value = "> 0"
		}
		lines = append(lines, "    "+d.condition+" "+value)
	}
	return strings.Join(lines, "\n")
}

func defence(item gamedata.Item) string {
	var has []string
	for _, d := range []struct {
		name  string
		value int
	}{{"armour", item.Armour}, {"evasion", item.Evasion}, {"energy-shield", item.EnergyShield}} {
		if d.value > 0 {
			has = append(has, d.name)
		}
	}
	return strings.Join(has, "+")
}

type expectation struct {
	Item   map[string]any `json:"item"`
	Expect string         `json:"expect"`
}

// expectations lists drops whose outcome must not change by accident.
func expectations(s Settings, data *gamedata.Data) (string, error) {
	var cases []expectation
	add := func(expect, base string, properties ...any) {
		item := map[string]any{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i].(string)] = properties[i+1]
		}
		cases = append(cases, expectation{item, expect})
	}
	for _, base := range []string{
		"Divine Orb", "Chaos Orb", "Exalted Orb", "Scroll of Wisdom", "Gold", "Uncut Skill Gem (Level 9)",
		"Uncut Support Gem (Level 3)", "Uncut Spirit Gem (Level 9)", "Ruby", "Adept Rune", "Amethyst Charm",
	} {
		add("Show", base)
	}
	add("Show", "Amethyst Ring", "Rarity", "Normal")

	white, offBuild := "Show", "Show"
	if s.Hide != "nothing" {
		white = "Hide"
	}
	if s.Hide == "white-and-offbuild" {
		offBuild = "Hide"
	}
	gear := func(base string, build bool) {
		magic := "Show"
		if !build {
			magic = offBuild
		}
		add(white, base, "Rarity", "Normal")
		add("Show", base, "Rarity", "Normal", "Sockets", 1)
		add("Show", base, "Rarity", "Normal", "Quality", 5)
		add(magic, base, "Rarity", "Magic")
		add("Show", base, "Rarity", "Magic", "Quality", 5)
		add("Show", base, "Rarity", "Rare")
		add("Show", base, "Rarity", "Unique")
	}
	first := func(match func(gamedata.Item) bool) (string, bool) {
		for _, name := range data.ItemNames {
			if _, gone := data.Removed[name]; !gone && match(data.Items[name]) {
				return name, true
			}
		}
		return "", false
	}
	for _, class := range GearClasses {
		if base, ok := first(func(i gamedata.Item) bool { return i.Classes[0] == class }); ok {
			gear(base, slices.Contains(s.Gear, class))
		}
	}
	for _, d := range Defences {
		if base, ok := first(func(i gamedata.Item) bool { return i.Classes[0] == "Boots" && defence(i) == d }); ok {
			gear(base, slices.Contains(s.Defences, d))
		}
	}
	lines := make([]string, len(cases))
	for i, c := range cases {
		raw, err := json.Marshal(c)
		if err != nil {
			return "", err
		}
		lines[i] = "  " + string(raw)
	}
	return "[\n" + strings.Join(lines, ",\n") + "\n]\n", nil
}
