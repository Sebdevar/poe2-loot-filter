// Package starter writes a filter from a few answers: gear, defences,
// how much to hide, and colours.
package starter

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// Settings are the answers a starter filter is made from.
type Settings struct {
	Name     string      `json:"name"`
	Gear     []string    `json:"gear"`     // weapon and off-hand classes for the build
	Defences []string    `json:"defences"` // the goal first, then the ones that are also fine
	Hide     string      `json:"hide"`     // one of HideLevels
	Icon     string      `json:"icon"`     // minimap shape for the build's gear
	Theme    theme.Theme `json:"theme"`
}

// The hide levels only concern gear without sockets or quality.
const (
	HideWhiteAndOffBuild = "white-and-offbuild"
	HideWhite            = "white"
	HideNothing          = "nothing"
)

// HideLevels are the choices for Settings.Hide, from most to least hidden.
var HideLevels = []string{HideWhiteAndOffBuild, HideWhite, HideNothing}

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

// CheckComplete reports what still has to be chosen before the filter is worth using.
// Without gear and defences, it would treat the player's own items as junk.
func (s Settings) CheckComplete() error {
	if !validName.MatchString(s.Name) {
		return fmt.Errorf("invalid name %q: use lower case letters, digits and hyphens", s.Name)
	}
	if len(s.Gear) == 0 || len(s.Defences) == 0 {
		return errors.New("choose at least one weapon or off-hand, and one kind of armour")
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
	return s.Theme.Check()
}
