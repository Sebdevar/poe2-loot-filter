package starter

import (
	"fmt"
	"maps"
	"slices"
)

// Step is how much a filter hides. It is a quick way to fill in many choices at once, which the
// player can still change one by one. So settings do not say which one it was.
type Step struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Note  string `json:"note"` // what it is good for

	hides    map[string][]string // rarities by kind, on top of what earlier steps hide
	outgrown bool                // hides flasks that are too weak by now
	improved bool                // hides white and magic gear with sockets or quality
}

// The steps that code needs to name.
const (
	StepAll     = "all"
	StepRelaxed = "relaxed"
)

// Steps are all of them, from least to most hidden. None hides uniques, currency, gems, quest
// items, or rares that the build can use: to miss one of those would hurt.
var Steps = []Step{
	{ID: StepAll, Label: "Show all", Note: "Hides nothing."},
	{ID: StepRelaxed, Label: "Relaxed", Note: "Good while you level.", hides: map[string][]string{
		KindWeapons: {Normal}, KindArmour: {Normal}, KindOtherGear: {Normal, Magic},
	}},
	{ID: "semi-strict", Label: "Semi-strict", Note: "Good near the end of the campaign.", outgrown: true, hides: map[string][]string{
		"Rings": {Normal}, "Amulets": {Normal}, "Belts": {Normal}, "Life Flasks": {Normal}, "Mana Flasks": {Normal}, "Charms": {Normal},
	}},
	{ID: "strict", Label: "Strict", Note: "Good for maps.", outgrown: true, improved: true, hides: map[string][]string{
		KindArmour: {Magic}, "Rings": {Magic}, "Amulets": {Magic}, "Belts": {Magic},
	}},
	{ID: "very-strict", Label: "Very strict", Note: "Good for late maps, when only the best drops matter.", outgrown: true, improved: true, hides: map[string][]string{
		KindWeapons: {Magic}, "Jewels": {Magic}, KindOtherGear: {Rare},
	}},
}

// stepHides reports whether a step, or one before it, hides a rarity of a kind.
func stepHides(step int, kind, rarity string) bool {
	return slices.ContainsFunc(Steps[:step+1], func(s Step) bool { return slices.Contains(s.hides[kind], rarity) })
}

// WithStep fills in what a step hides, in place of the player's choices about the same things.
// Choices about uniques, levels and looks stay.
func (s Settings) WithStep(id string) (Settings, error) {
	at := slices.IndexFunc(Steps, func(step Step) bool { return step.ID == id })
	if at < 0 {
		return s, fmt.Errorf("unknown strictness %q", id)
	}
	s.Changes = maps.Clone(s.Changes)
	if s.Changes == nil {
		s.Changes = map[string]Change{}
	}
	for _, look := range ImprovedLooks {
		s.setShow(look, !Steps[at].improved)
	}
	for _, kind := range Kinds {
		for _, rarity := range kind.Rarities {
			if rarity == Unique {
				continue
			}
			var err error
			if s, err = s.Choose([]string{kind.ID}, []string{rarity}, !stepHides(at, kind.ID, rarity)); err != nil {
				return s, err
			}
		}
		if kind.Outgrows {
			s.setOutgrown(kind, Steps[at].outgrown)
		}
	}
	return s, nil
}

// Step is the ID of the step that hides the same as these settings, or empty if the player made
// their own mix. Uniques and levels do not count, because no step is about them.
func (s Settings) Step() string {
	for at, step := range Steps {
		if s.follows(at, false) {
			return step.ID
		}
	}
	return ""
}

// StepAndSwitches reports whether a step and the switches for whole kinds, such as rings, explain
// all that is hidden. Uniques and levels do not count.
func (s Settings) StepAndSwitches() bool {
	for at := range Steps {
		if s.follows(at, true) {
			return true
		}
	}
	return false
}

// switched reports whether all of a kind shows, or nothing, apart from uniques.
func (s Settings) switched(kind Kind) bool {
	return !kind.Gear && !slices.ContainsFunc(kind.Rarities, func(rarity string) bool {
		return rarity != Unique && s.Shows(kind, rarity) != s.ShowsAny(kind)
	})
}

// follows reports whether the settings hide the same as a step, apart from switched kinds if those are allowed.
func (s Settings) follows(step int, switches bool) bool {
	for _, look := range ImprovedLooks {
		if s.hides(look) != Steps[step].improved {
			return false
		}
	}
	for _, kind := range Kinds {
		if !(switches && s.switched(kind)) && slices.ContainsFunc(kind.Rarities, func(rarity string) bool {
			return rarity != Unique && s.Shows(kind, rarity) == stepHides(step, kind.ID, rarity)
		}) {
			return false
		}
		if kind.Outgrows && s.Kinds[kind.ID].Outgrown != Steps[step].outgrown {
			return false
		}
	}
	return true
}

// setShow shows or hides a look that shows by default.
func (s Settings) setShow(look string, show bool) {
	change := s.Changes[look]
	change.Show = nil
	if !show {
		change.Show = &show
	}
	s.setChange(look, change)
}

func (s Settings) setOutgrown(kind Kind, hide bool) {
	rule := s.Kinds[kind.ID]
	rule.Outgrown = hide
	s.setRule(kind.ID, rule)
}
