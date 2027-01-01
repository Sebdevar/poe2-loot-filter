package maker

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func ready(m Maker) starter.Settings {
	s := m.Options().Start
	s.Gear, s.Defences = []string{"Bows"}, []string{"evasion"}
	return s
}

func preview(t *testing.T, m Maker, s starter.Settings, area int) Preview {
	t.Helper()
	got, err := m.Preview(PreviewRequest{s, area})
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
			want := !preview(t, m, s, 65).Kinds[kind.ID].Show[rarity]
			raw, err := json.Marshal(ChooseRequest{s, []string{kind.ID}, []string{rarity}, want})
			if err != nil {
				t.Fatal(err)
			}
			if message := call(t, m, "choose", string(raw), &s); message != "" {
				t.Fatal(message)
			}
			got := preview(t, m, s, 65)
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
		if got := preview(t, m, s, 65).Beyond; got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}

func TestLevelsInThePreview(t *testing.T) {
	m, _ := open(t)
	s := ready(m)
	if preview(t, m, s, 65).UsesLevels {
		t.Error("levels matter before any was chosen")
	}
	s.Kinds["Life Flasks"] = starter.KindRule{Outgrown: true}
	hidden := func(area int) []string {
		got := preview(t, m, s, area)
		if !got.UsesLevels || !strings.Contains(got.Summary, "some life flasks, by level") {
			t.Errorf("got %v, %q", got.UsesLevels, got.Summary)
		}
		var names []string
		for _, drop := range got.Drops {
			if drop.Kind == "Life Flasks" && drop.Hidden {
				names = append(names, drop.Name)
			}
		}
		return names
	}
	if low, high := hidden(5), hidden(40); len(low) > 0 || !slices.Equal(high, []string{"Lesser Life Flask"}) {
		t.Errorf("hidden at 5: %v, at 40: %v", low, high)
	}
	s.Kinds["Life Flasks"] = starter.KindRule{From: 50, To: 20}
	if preview(t, m, s, 30).Kinds["Life Flasks"].Warning == "" {
		t.Error("no warning about levels that cannot both hold")
	}
}
