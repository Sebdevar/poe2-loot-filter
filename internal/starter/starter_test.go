package starter

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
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
		"unknown item":     func(s *Settings) { s.Items = map[string]string{"Mud Orb": TreatOwn} },
		"quote in an item": func(s *Settings) { s.Items = map[string]string{"x\"\nHide": TreatOwn} },
		"odd treatment":    func(s *Settings) { s.Items = map[string]string{"Chaos Orb": "eat"} },
		"look of no item":  func(s *Settings) { s.Changes = map[string]Change{ItemLook("Chaos Orb"): {}} },
		"unknown look":     func(s *Settings) { s.Changes = map[string]Change{"mud": {}} },
		"huge size":        func(s *Settings) { n := 99; s.Changes = map[string]Change{LookRare: {Size: &n}} },
		"unknown beam":     func(s *Settings) { b := "x"; s.Changes = map[string]Change{LookRare: {Beam: &b}} },
		"unknown kind":     func(s *Settings) { s.Kinds = map[string]KindRule{"Hats": {}} },
		"rare flask":       func(s *Settings) { s.Kinds = map[string]KindRule{"Life Flasks": {Show: map[string]bool{Rare: true}}} },
		"level too high":   func(s *Settings) { s.Kinds = map[string]KindRule{"Rings": {From: 101}} },
		"outgrown ring":    func(s *Settings) { s.Kinds = map[string]KindRule{"Rings": {Outgrown: true}} },
		"look of a kind":   func(s *Settings) { s.Changes = map[string]Change{KindLook("Life Flasks", Rare): {}} },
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
			usualItems{data: data}.ofClass("Wands"):       true,
			usualItems{data: data}.boots("energy-shield"): true,
			usualItems{data: data}.ofClass("Bows"):        false,
			usualItems{data: data}.boots("armour"):        false,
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

// Every look needs a sample with that look, or the player cannot see and change it.
func TestSamplesHaveTheirLook(t *testing.T) {
	data := load(t)
	s := witch(t)
	s.Defences = []string{"energy-shield", "evasion"}
	blocks := map[int]string{} // look by line
	text, err := Text(s)
	if err != nil {
		t.Fatal(err)
	}
	parsed := filter.Parse(text).Blocks
	for _, section := range rules(s) {
		for _, b := range section.written() {
			blocks[parsed[len(blocks)].Line] = b.id
		}
	}
	missing := maps.Clone(LookNames)
	for _, sample := range Samples(s, data) {
		got, err := filter.Explain(text, sample.Item, data)
		if err != nil {
			t.Fatal(err)
		}
		if block, _ := got.Decider(); blocks[block.Line] != sample.Look {
			t.Errorf("%s: has look %q, want %q", sample.Caption, blocks[block.Line], sample.Look)
		}
		delete(missing, sample.Look)
	}
	if len(missing) > 0 {
		t.Errorf("no sample for %v", missing)
	}
}

func TestChanges(t *testing.T) {
	data := load(t)
	s := witch(t)
	pink, size, solid, silent, hidden, always, moon := color(t, "pink"), 20, 100, 0, false, BeamAlways, "Moon"
	s.Changes = map[string]Change{
		LookRare:       {Text: &pink, Size: &size, Solid: &solid, Beam: &always, Icon: &moon},
		LookRareWeapon: {Sound: &silent, Show: &hidden},
	}
	text, err := Checked(s, data)
	if err != nil {
		t.Fatal(err)
	}
	explain := func(base string) filter.Explanation {
		got, err := filter.Explain(text, filter.Item{"BaseType": base, "Rarity": "Rare"}, data)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	want := []filter.Style{
		{Keyword: "SetFontSize", Value: "20"}, {Keyword: "SetTextColor", Value: channels(pink)},
		{Keyword: "SetBackgroundColor", Value: "0 0 0 255"}, {Keyword: "PlayEffect", Value: "Pink"},
		{Keyword: "MinimapIcon", Value: "1 Pink Moon"},
	}
	if got := explain(usualItems{data: data}.ofClass("Bows")); !slices.Equal(got.Styles, want) {
		t.Errorf("got %v, want %v", got.Styles, want)
	}
	if got := explain(usualItems{data: data}.ofClass("Wands")); got.Result() != "Hide" || len(got.Styles) > 0 {
		t.Errorf("got %v", got)
	}
}

func TestSingleItems(t *testing.T) {
	data := load(t)
	s := witch(t)
	size := 45
	s.Items = map[string]string{
		"Chaos Orb": LookJackpot, "Divine Orb": TreatNormal, "Exalted Orb": TreatOwn, "Scroll of Wisdom": TreatHide,
		"Sapphire Ring": TreatOwn, "Regal Orb": LookCrafting,
	}
	s.Changes = map[string]Change{ItemLook("Exalted Orb"): {Size: &size}}
	text, err := Checked(s, data)
	if err != nil {
		t.Fatal(err)
	}
	for base, want := range map[string]string{
		"Chaos Orb": "40", "Divine Orb": "28", "Exalted Orb": "45", "Scroll of Wisdom": "hidden", "Regal Orb": "30",
	} {
		got, err := filter.Explain(text, filter.Item{"BaseType": base}, data)
		if err != nil {
			t.Fatal(err)
		}
		size := "hidden"
		if len(got.Styles) > 0 {
			size = got.Styles[0].Value
		}
		if size != want {
			t.Errorf("%s: got %s, want %s", base, size, want)
		}
	}
	if got := s.ChangedItems(); slices.Contains(got, "Regal Orb") || len(got) != 5 {
		t.Errorf("got %v", got)
	}
	seen := map[string]int{}
	for _, sample := range Samples(s, data) {
		seen[sample.Look]++
		if sample.Item["BaseType"] == "Sapphire Ring" && sample.Look != ItemLook("Sapphire Ring") {
			t.Error("an item with its own look stands for its kind")
		}
	}
	for _, look := range []string{LookValuable, LookRareJewellery, LookOther, ItemLook("Exalted Orb"), ItemLook("Scroll of Wisdom")} {
		if seen[look] == 0 {
			t.Errorf("no sample for %s", look)
		}
	}
}

// Emptying a group must not leave a block that matches everything or nothing.
func TestEmptyCurrencyGroup(t *testing.T) {
	data := load(t)
	s := witch(t)
	s.Items = map[string]string{}
	for _, name := range currencyGroups[0].items {
		s.Items[name] = TreatNormal
	}
	if _, err := Checked(s, data); err != nil {
		t.Error(err)
	}
	if _, ok := Looks(s)[LookJackpot]; ok {
		t.Error("the empty group still has a rule")
	}
}

// Sending every value of a look back as a change must not alter the filter.
func TestLooksDescribeTheFilter(t *testing.T) {
	s := witch(t)
	before := Looks(s)
	s.Changes = Looks(s)
	if after := Looks(s); !reflect.DeepEqual(before, after) {
		t.Error("a look changed when nothing was edited")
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
