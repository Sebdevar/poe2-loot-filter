// Package starter writes a filter from a few answers: gear, defences,
// how much to hide, and colours.
package starter

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// Settings are the answers a starter filter is made from.
type Settings struct {
	Name     string              `json:"name"`
	Gear     []string            `json:"gear"`     // weapon and off-hand classes for the build
	Defences []string            `json:"defences"` // the goal first, then the ones that are also fine
	Hide     string              `json:"hide"`     // one of HideLevels
	Icon     string              `json:"icon"`     // minimap shape for the build's gear
	Theme    theme.Theme         `json:"theme"`
	Changes  map[string]Change   `json:"changes"` // to single looks, by look ID
	Items    map[string]string   `json:"items"`   // how to treat single items, by base type: one of Treatments
	Kinds    map[string]KindRule `json:"kinds"`   // rarities and levels for types of item, by Kind.ID
}

// The hide levels only concern gear without sockets or quality.
const (
	HideWhiteAndOffBuild = "white-and-offbuild"
	HideWhite            = "white"
	HideNothing          = "nothing"
)

// HideLevels are the choices for Settings.Hide, from most to least hidden.
var HideLevels = []string{HideWhiteAndOffBuild, HideWhite, HideNothing}

// hiddenBy lists the looks that each level hides.
var hiddenBy = map[string][]string{
	HideWhiteAndOffBuild: {LookPlainWhite, LookPlainMagic},
	HideWhite:            {LookPlainWhite},
}

// hides reports whether drops with this look are hidden, by the level or by the player's own change.
func (s Settings) hides(look string) bool {
	if show := s.Changes[look].Show; show != nil {
		return !*show
	}
	item, _ := strings.CutPrefix(look, "item:")
	return s.Items[item] == TreatHide || slices.Contains(hiddenBy[s.Hide], look)
}

// Defences are the choices for Settings.Defences.
var Defences = []string{
	"armour", "evasion", "energy-shield", "armour+evasion", "armour+energy-shield", "evasion+energy-shield",
}

// Weapons and OffHands are the classes that drop today. The game data also has flails,
// claws and axes, which are not released. A starter filter shows them.
var (
	Weapons = []string{
		"Bows", "Crossbows", "Daggers", "One Hand Maces", "One Hand Swords", "Quarterstaves", "Sceptres",
		"Spears", "Staves", "Talismans", "Traps", "Two Hand Maces", "Two Hand Swords", "Wands",
	}
	OffHands = []string{"Bucklers", "Tower Shields", "Crest Shields", "Targes", "Foci", "Quivers"}
)

// GearClasses are the choices for Settings.Gear.
var GearClasses = slices.Concat(OffHands, Weapons)

var armourClasses = []string{"Body Armours", "Helmets", "Gloves", "Boots"}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CheckBuild reports what still has to be chosen before the filter is worth using.
// Without gear and defences, it would treat the player's own items as junk.
func (s Settings) CheckBuild() error {
	if len(s.Gear) == 0 || len(s.Defences) == 0 {
		return errors.New("choose at least one weapon or off-hand, and one kind of armour")
	}
	return nil
}

// CheckComplete reports what stops the filter from becoming a file.
func (s Settings) CheckComplete() error {
	if !validName.MatchString(s.Name) {
		return fmt.Errorf("invalid name %q: use lower case letters, digits and hyphens", s.Name)
	}
	if err := s.CheckBuild(); err != nil {
		return err
	}
	return s.check()
}

// check refuses values that do not exist. Missing gear or defences are fine, for a preview.
func (s Settings) check() error {
	for _, c := range []struct {
		label         string
		given, choice []string
	}{
		{"gear class", s.Gear, GearClasses},
		{"defence", s.Defences, Defences},
		{"hide level", []string{s.Hide}, HideLevels},
		{"icon", []string{s.Icon}, filter.Shapes},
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
	if err := s.checkItems(); err != nil {
		return err
	}
	if err := s.checkKinds(); err != nil {
		return err
	}
	for look, change := range s.Changes {
		item, single := strings.CutPrefix(look, "item:")
		_, known := LookNames[look]
		_, _, kind := parseKindLook(look)
		if !known && !kind && !(single && s.hasRule(item)) {
			return fmt.Errorf("unknown look %q", look)
		}
		if err := change.check(); err != nil {
			return fmt.Errorf("%s: %w", LookName(look), err)
		}
	}
	return s.Theme.Check()
}
