package starter

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
)

func withStep(t *testing.T, s Settings, id string) Settings {
	t.Helper()
	s, err := s.WithStep(id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEveryStepHidesMoreThanTheOneBefore(t *testing.T) {
	data := load(t)
	var before map[string]bool
	for _, step := range Steps {
		s := withStep(t, witch(t), step.ID)
		if got := s.Step(); got != step.ID {
			t.Errorf("%s is taken for %q", step.ID, got)
		}
		if _, err := Checked(s, data); err != nil {
			t.Errorf("%s: %v", step.ID, err)
		}
		shown := map[string]bool{}
		for _, kind := range Kinds {
			for _, rarity := range kind.Rarities {
				shown[kind.Name(rarity)] = s.Shows(kind, rarity)
			}
		}
		for name, now := range shown {
			if now && before != nil && !before[name] {
				t.Errorf("%s shows %s again", step.ID, name)
			}
		}
		if maps.Equal(shown, before) {
			t.Errorf("%s hides nothing new", step.ID)
		}
		before = shown
	}
}

// To miss one of these would hurt, however much the player hides.
func TestNoStepHidesTheBest(t *testing.T) {
	data := load(t)
	s := withStep(t, witch(t), Steps[len(Steps)-1].ID)
	for _, item := range []filter.Item{
		{"BaseType": "Divine Orb"}, {"BaseType": "Exalted Orb"}, {"BaseType": "Scroll of Wisdom"}, {"BaseType": "Gold"},
		{"BaseType": "Iron Ring", "Rarity": Unique}, {"BaseType": "Artillery Bow", "Rarity": Unique},
		{"BaseType": "Iron Ring", "Rarity": Rare}, {"BaseType": "Acrid Wand", "Rarity": Rare}, {"BaseType": "Emerald", "Rarity": Rare},
	} {
		if got := result(t, s, data, item); got != "Show" {
			t.Errorf("%v: %s", item, got)
		}
	}
}

func TestStepKeepsOtherChoices(t *testing.T) {
	start := witch(t)
	if got := withStep(t, start, StepRelaxed); len(got.Kinds) > 0 || len(got.Changes) > 0 {
		t.Errorf("the default is not the relaxed step: %v, %v", got.Kinds, got.Changes)
	}
	size := 30
	start.Kinds = map[string]KindRule{"Rings": {From: 20, Show: map[string]bool{Unique: false, Rare: false}}}
	start.Changes = map[string]Change{LookWhiteUseful: {Size: &size}}
	if got := start.Step(); got != "" {
		t.Errorf("an own mix is taken for %q", got)
	}
	strict := withStep(t, start, "strict")
	rings := strict.Kinds["Rings"]
	if rings.From != 20 || rings.Show[Unique] || !strict.Shows(Kinds[slices.IndexFunc(Kinds, func(k Kind) bool { return k.ID == "Rings" })], Rare) {
		t.Errorf("rings: %+v", rings)
	}
	if got := strict.Changes[LookWhiteUseful]; got.Size == nil || *got.Size != size {
		t.Error("the size is gone")
	}
	back := withStep(t, strict, StepRelaxed)
	want := map[string]KindRule{"Rings": {From: 20, Show: map[string]bool{Unique: false}}}
	if !reflect.DeepEqual(back.Kinds, want) || !reflect.DeepEqual(back.Changes, start.Changes) {
		t.Errorf("back to relaxed: %+v, %+v", back.Kinds, back.Changes)
	}
	if start.Kinds["Rings"].Show[Rare] || start.Changes[LookWhiteUseful].Show != nil {
		t.Error("the settings it was given have changed")
	}
}

func TestUnknownStep(t *testing.T) {
	if _, err := witch(t).WithStep("extreme"); err == nil {
		t.Error("accepted")
	}
}

func TestStepsInWords(t *testing.T) {
	for id, want := range map[string][]string{
		StepAll:       nil,
		StepRelaxed:   {"white weapons, armour and gear for other builds", "magic gear for other builds"},
		"semi-strict": {"white equipment", "magic gear for other builds", "outgrown life flasks and mana flasks"},
		"very-strict": {"white equipment", "magic equipment except life flasks, mana flasks and charms",
			"rare gear for other builds", "outgrown life flasks and mana flasks"},
	} {
		if got := withStep(t, witch(t), id).Hidden(); !slices.Equal(got, want) {
			t.Errorf("%s: %q", id, got)
		}
	}
}
