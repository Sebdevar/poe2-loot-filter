package maker

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func ready(m Maker) starter.Settings {
	s := m.Options().Start
	s.Gear, s.Defences = []string{"Bows"}, []string{"evasion"}
	return s
}

func preview(t *testing.T, m Maker, s starter.Settings) Preview {
	t.Helper()
	got, err := m.Preview(s)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// What the grid says must be what the preview shows, for every button.
func TestChoosingInThePreview(t *testing.T) {
	m, _ := open(t)
	for _, kind := range starter.Kinds {
		for _, rarity := range kind.Rarities {
			s := ready(m)
			want := !preview(t, m, s).Kinds[kind.ID].Show[rarity]
			raw, err := json.Marshal(ChooseRequest{s, []string{kind.ID}, []string{rarity}, want})
			if err != nil {
				t.Fatal(err)
			}
			if message := call(t, m, "choose", string(raw), &s); message != "" {
				t.Fatal(message)
			}
			got := preview(t, m, s)
			if got.Kinds[kind.ID].Show[rarity] != want {
				t.Errorf("%s %s: the grid did not change", rarity, kind.ID)
			}
			for _, drop := range got.Drops {
				if drop.Kind != "" && drop.Hidden == got.Kinds[drop.Kind].Show[drop.Rarity] {
					t.Errorf("after %s %s: %s %s (%s) hidden %v", rarity, kind.ID, drop.Rarity, drop.Kind, drop.Name, drop.Hidden)
				}
				if _, ok := got.Looks[drop.Look]; !ok {
					t.Errorf("%s has no look to edit", drop.Name)
				}
			}
			if _, err := m.Download(s); err != nil {
				t.Errorf("%s %s: %v", rarity, kind.ID, err)
			}
		}
	}
}

func TestBeyondBasic(t *testing.T) {
	m, _ := open(t)
	size := 30
	for name, test := range map[string]struct {
		change func(*starter.Settings)
		want   string
	}{
		"nothing":   {func(*starter.Settings) {}, ""},
		"rings off": {func(s *starter.Settings) { *s, _ = s.Choose([]string{"Rings"}, nil, false) }, ""},
		"white rings off": {func(s *starter.Settings) {
			*s, _ = s.Choose([]string{"Rings"}, []string{starter.Normal}, false)
		}, levelAdvanced},
		"white gear": {func(s *starter.Settings) {
			*s, _ = s.Choose([]string{starter.KindWeapons}, []string{starter.Normal}, true)
		}, levelAdvanced},
		"a look":  {func(s *starter.Settings) { s.Changes[starter.LookRare] = starter.Change{Size: &size} }, levelAdvanced},
		"a level": {func(s *starter.Settings) { s.Kinds["Rings"] = starter.KindRule{From: 20} }, levelExpert},
		"an item": {func(s *starter.Settings) { s.Items["Gold"] = starter.TreatHide }, levelExpert},
	} {
		s := ready(m)
		test.change(&s)
		if got := preview(t, m, s).Beyond; got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}

// A level must not make a type look hidden, or shown, everywhere: the preview has both sides.
func TestLevelsInThePreview(t *testing.T) {
	m, _ := open(t)
	s := ready(m)
	if preview(t, m, s).UsesLevels {
		t.Error("levels matter before any was chosen")
	}
	ring, flask := "Iron Ring", "Lesser Life Flask"
	for name, test := range map[string]struct {
		kind, item    string
		rule          starter.KindRule
		shown, hidden []string
	}{
		"none":       {"Rings", ring, starter.KindRule{}, []string{"White rings"}, nil},
		"from":       {"Rings", ring, starter.KindRule{From: 70}, []string{"White rings, from area level 70"}, []string{"White rings, up to area level 69"}},
		"lowest":     {"Rings", ring, starter.KindRule{From: 1}, []string{"White rings"}, nil},
		"to":         {"Rings", ring, starter.KindRule{To: 20}, []string{"White rings, up to area level 20"}, []string{"White rings, from area level 21"}},
		"highest":    {"Rings", ring, starter.KindRule{To: 100}, []string{"White rings"}, nil},
		"one level":  {"Rings", ring, starter.KindRule{To: 1}, []string{"White rings, only area level 1"}, []string{"White rings, from area level 2"}},
		"between":    {"Rings", ring, starter.KindRule{From: 20, To: 40}, []string{"White rings, area level 20 to 40"}, []string{"White rings, up to area level 19", "White rings, from area level 41"}},
		"item level": {"Rings", ring, starter.KindRule{ItemLevel: 75}, []string{"White rings, from item level 75"}, []string{"White rings, up to item level 74"}},
		"both":       {"Rings", ring, starter.KindRule{From: 10, ItemLevel: 75}, []string{"White rings, from level 75"}, []string{"White rings, up to level 74"}},
		"impossible": {"Rings", ring, starter.KindRule{From: 50, To: 20}, nil, []string{"White rings"}},
		"rarity off": {"Rings", ring, starter.KindRule{From: 50, Show: map[string]bool{starter.Normal: false}}, nil, []string{"White rings"}},
		"outgrown":   {"Life Flasks", flask, starter.KindRule{Outgrown: true}, []string{"White life flasks, up to area level 13"}, []string{"White life flasks, from area level 14"}},
		"strongest":  {"Life Flasks", "Ultimate Life Flask", starter.KindRule{Outgrown: true}, []string{"Magic life flasks"}, nil},
	} {
		s := ready(m)
		s.Kinds[test.kind] = test.rule
		got := preview(t, m, s)
		var shown, hidden []string
		for _, drop := range got.Drops {
			switch {
			case drop.Name != test.item:
			case drop.Hidden:
				hidden = append(hidden, drop.Caption)
			default:
				shown = append(shown, drop.Caption)
			}
		}
		if !slices.Equal(shown, test.shown) || !slices.Equal(hidden, test.hidden) {
			t.Errorf("%s: shown %q, hidden %q", name, shown, hidden)
		}
		if got.UsesLevels != test.rule.HasLevels() || (got.Kinds[test.kind].Warning != "") != test.rule.Impossible() {
			t.Errorf("%s: uses levels %v, warning %q", name, got.UsesLevels, got.Kinds[test.kind].Warning)
		}
	}
}

// The ranges in the captions must be what the filter does at every single level.
func TestStepsMissNothing(t *testing.T) {
	m, data := open(t)
	s := ready(m)
	s.Kinds = map[string]starter.KindRule{
		"Rings": {From: 20, To: 40}, "Charms": {From: 5, ItemLevel: 30}, "Life Flasks": {Outgrown: true, To: 90},
		starter.KindWeapons: {ItemLevel: 20, Magic: map[string]int{"Bows": 50, "Spears": 30}}, starter.KindOtherGear: {To: 60},
	}
	text, err := starter.Text(s)
	if err != nil {
		t.Fatal(err)
	}
	file := filter.Parse(text)
	var every []int
	for level := starter.Levels.Min; level <= starter.Levels.Max; level++ {
		every = append(every, level)
	}
	for _, sample := range starter.Samples(s, data) {
		kind, _ := s.KindOf(data.Items[sample.Item["BaseType"]])
		got, err := m.spans(file, sample.Item, s.Kinds[kind.ID].Steps())
		if err != nil {
			t.Fatal(err)
		}
		want, err := m.spans(file, sample.Item, every)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.EqualFunc(got, want, func(a, b span) bool { return a.from == b.from && a.to == b.to && a.hidden() == b.hidden() }) {
			t.Errorf("%s: got %d ranges, want %d", sample.Caption, len(got), len(want))
		}
	}
}

// A step is a choice in Basic, so the page must not send the player to another level for it.
func TestStepsBelongToBasic(t *testing.T) {
	m, _ := open(t)
	for _, step := range starter.Steps {
		s, err := ready(m).WithStep(step.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got := preview(t, m, s); got.Beyond != "" || got.Step != step.ID {
			t.Errorf("%s: beyond %q, step %q", step.ID, got.Beyond, got.Step)
		}
	}
	mixed, err := ready(m).WithStep("strict")
	if err != nil {
		t.Fatal(err)
	}
	if mixed, err = mixed.Choose([]string{"Charms"}, nil, false); err != nil {
		t.Fatal(err)
	}
	if got := preview(t, m, mixed); got.Step != "" || got.Beyond != "" {
		t.Errorf("without charms: beyond %q, step %q", got.Beyond, got.Step)
	}
	if mixed, err = mixed.Choose([]string{"Rings"}, []string{starter.Magic}, true); err != nil {
		t.Fatal(err)
	}
	if got := preview(t, m, mixed); got.Step != "" || got.Beyond == "" {
		t.Errorf("own mix: beyond %q, step %q", got.Beyond, got.Step)
	}
}

// Hiding something must not move the other drops in the preview.
func TestHiddenDropsKeepTheirPlace(t *testing.T) {
	m, _ := open(t)
	all, err := ready(m).WithStep(starter.StepAll)
	if err != nil {
		t.Fatal(err)
	}
	before := preview(t, m, all).Drops
	for _, kind := range starter.Kinds {
		for _, rarity := range kind.Rarities {
			s, err := all.Choose([]string{kind.ID}, []string{rarity}, false)
			if err != nil {
				t.Fatal(err)
			}
			after := preview(t, m, s).Drops
			if len(after) != len(before) {
				t.Errorf("%s: %d drops instead of %d", kind.Name(rarity), len(after), len(before))
				continue
			}
			for i, drop := range after {
				old := before[i]
				if drop.Name != old.Name || drop.Caption != old.Caption || drop.Group != old.Group || drop.Label.Size != old.Label.Size || drop.Label.Text != old.Label.Text {
					t.Errorf("%s: %s (%s) became %+v, was %+v", kind.Name(rarity), old.Name, old.Caption, drop.Label, old.Label)
				}
			}
		}
	}
}
