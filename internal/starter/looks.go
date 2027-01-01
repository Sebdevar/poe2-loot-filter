package starter

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// The looks a filter gives to drops. Several rules can share one.
const (
	LookJackpot       = "jackpot"
	LookValuable      = "valuable"
	LookCrafting      = "crafting"
	LookUniqueBuild   = "unique-build"
	LookUnique        = "unique"
	LookGem           = "gem"
	LookQuest         = "quest"
	LookRareWeapon    = "rare-weapon"
	LookRareGoal      = "rare-goal"
	LookRareFine      = "rare-fine"
	LookRareJewellery = "rare-jewellery"
	LookRare          = "rare"
	LookMagicBuild    = "magic-build"
	LookMagicUseful   = "magic-useful"
	LookWhiteUseful   = "white-useful"
	LookPlainMagic    = "plain-magic"
	LookPlainWhite    = "plain-white"
	LookMagic         = "magic"
	LookOther         = "other"
)

// LookNames say in words which drops have a look, for all but single items.
var LookNames = map[string]string{
	LookJackpot:       "Jackpot currency",
	LookValuable:      "Valuable currency",
	LookCrafting:      "Currency for crafting",
	LookUniqueBuild:   "Uniques for your build",
	LookUnique:        "Uniques for other builds, and unique jewellery",
	LookGem:           "Uncut gems",
	LookQuest:         "Quest items",
	LookRareWeapon:    "Rare weapons and off-hands for your build",
	LookRareGoal:      "Rare armour, your goal",
	LookRareFine:      "Rare armour, also fine",
	LookRareJewellery: "Rare jewellery and jewels",
	LookRare:          "Rares for other builds",
	LookMagicBuild:    "Magic gear for your build",
	LookMagicUseful:   "Magic gear with sockets or quality",
	LookWhiteUseful:   "White gear with sockets or quality",
	LookPlainMagic:    "Plain magic gear for other builds",
	LookPlainWhite:    "Plain white gear",
	LookMagic:         "Magic flasks, charms and jewellery",
	LookOther:         "Everything without its own rule",
}

// Beams are the choices for Change.Beam.
var Beams = []string{BeamNone, BeamShort, BeamAlways}

// The kinds of beam.
const (
	BeamNone   = "none"
	BeamShort  = "short" // only as the item lands
	BeamAlways = "always"
)

// NoIcon is the choice for Change.Icon that removes the minimap icon.
const NoIcon = "none"

// Range is the lowest and highest value of a number.
type Range struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// The numbers a player can choose.
var (
	Sizes   = Range{18, 45}
	Solids  = Range{0, 100}
	Sounds  = Range{0, 16} // 0 is silent
	Volumes = Range{0, 300}
)

// Change is what a player does differently for one look. Missing values keep the default.
type Change struct {
	Show       *bool          `json:"show,omitempty"`
	Size       *int           `json:"size,omitempty"`
	Text       *palette.Color `json:"text,omitempty"`
	Border     *palette.Color `json:"border,omitempty"`
	Background *palette.Color `json:"background,omitempty"`
	Solid      *int           `json:"solid,omitempty"` // percent, how much the background hides
	Sound      *int           `json:"sound,omitempty"`
	Volume     *int           `json:"volume,omitempty"`
	Beam       *string        `json:"beam,omitempty"`
	Icon       *string        `json:"icon,omitempty"`
}

func (c Change) check() error {
	for _, n := range []struct {
		label  string
		value  *int
		limits Range
	}{{"size", c.Size, Sizes}, {"solidity", c.Solid, Solids}, {"sound", c.Sound, Sounds}, {"volume", c.Volume, Volumes}} {
		if n.value != nil && (*n.value < n.limits.Min || *n.value > n.limits.Max) {
			return fmt.Errorf("%s must be from %d to %d", n.label, n.limits.Min, n.limits.Max)
		}
	}
	if c.Beam != nil && !slices.Contains(Beams, *c.Beam) {
		return fmt.Errorf("unknown beam %q", *c.Beam)
	}
	if c.Icon != nil && *c.Icon != NoIcon && !slices.Contains(filter.Shapes, *c.Icon) {
		return fmt.Errorf("unknown icon %q", *c.Icon)
	}
	return nil
}

// Drawn when the filter sets no background: about what the game does by itself.
var gameBackground = background{alpha: 186}

const defaultVolume = 100

// apply gives a block the player's changes.
func (c Change) apply(b block) block {
	s := &b.style
	if c.Show != nil {
		b.hide = !*c.Show
	}
	if c.Size != nil {
		s.size = *c.Size
	}
	if c.Text != nil {
		s.text = c.Text
	}
	if c.Border != nil {
		s.border = c.Border
	}
	if c.Background != nil || c.Solid != nil {
		fill := gameBackground
		if s.background != nil {
			fill = *s.background
		}
		if c.Background != nil {
			fill.color = *c.Background
		}
		if c.Solid != nil {
			fill.alpha = uint8(math.Round(float64(*c.Solid) * 2.55))
		}
		s.background = &fill
	}
	if c.Sound != nil {
		s.sound.id = *c.Sound
		if s.sound.volume == 0 {
			s.sound.volume = defaultVolume
		}
	}
	if c.Volume != nil {
		s.sound.volume = *c.Volume
	}
	if c.Beam != nil {
		color := s.gameColor()
		s.beam = map[string]string{BeamNone: "", BeamShort: color + " Temp", BeamAlways: color}[*c.Beam]
	}
	if c.Icon != nil {
		if *c.Icon == NoIcon {
			s.icon = icon{}
		} else {
			if s.icon.shape == "" {
				s.icon = icon{size: 1, color: s.gameColor()}
			}
			s.icon.shape = *c.Icon
		}
	}
	return b
}

// gameColor is the colour for a new beam or icon: the one the look has already, or else close to its text.
func (s style) gameColor() string {
	switch {
	case s.icon.color != "":
		return s.icon.color
	case s.text != nil:
		return theme.NearestGameColor(*s.text)
	}
	return "White"
}

// Looks describes every look the filter has now, with all values filled in, ready to edit.
func Looks(s Settings) map[string]Change {
	looks, usual := map[string]Change{}, map[string]block{}
	for _, section := range rules(s) {
		for _, b := range section.blocks {
			if !b.extra {
				looks[b.id], usual[b.id] = b.describe(), b
			}
		}
	}
	for _, kind := range Kinds {
		if kind.Gear {
			continue
		}
		for _, rarity := range kind.Rarities {
			id := KindLook(kind.ID, rarity)
			look := usual[SharedLook(id)]
			look.hide = false // the kind decides
			own := s.Changes[id].apply(look).describe()
			show := s.Shows(kind, rarity)
			own.Show = &show
			looks[id] = own
		}
	}
	return looks
}

// BlockLooks gives the look ID of every block in the filter's text, in order. Rules about
// levels have none that can be edited.
func BlockLooks(s Settings) []string {
	var looks []string
	for _, section := range rules(s) {
		for _, b := range section.written() {
			looks = append(looks, b.id)
		}
	}
	return looks
}

func (b block) describe() Change {
	s, show := b.style, !b.hide
	fill, text, border := gameBackground, rgb(200, 200, 200), rgb(0, 0, 0)
	if s.background != nil {
		fill = *s.background
	}
	if s.text != nil {
		text = *s.text
	}
	if s.border != nil {
		border = *s.border
	}
	solid := int(math.Round(float64(fill.alpha) / 2.55))
	beam, shape := BeamNone, NoIcon
	if s.beam != "" {
		beam = BeamAlways
		if strings.HasSuffix(s.beam, " Temp") {
			beam = BeamShort
		}
	}
	if s.icon.shape != "" {
		shape = s.icon.shape
	}
	return Change{Show: &show, Size: &s.size, Text: &text, Border: &border, Background: &fill.color, Solid: &solid,
		Sound: &s.sound.id, Volume: &s.sound.volume, Beam: &beam, Icon: &shape}
}
