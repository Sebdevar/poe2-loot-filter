// Package theme turns the colours a player picks into every shade a filter needs.
package theme

import (
	"fmt"
	"math"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
)

// Theme is what a player can choose. The accent marks gear for the build,
// text colours tell what kind of drop it is.
type Theme struct {
	Accent palette.Color            `json:"accent"`
	Text   map[string]palette.Color `json:"text"` // by TextKind ID; missing ones keep their default
}

// TextKind is a kind of drop with its own text colour.
type TextKind struct {
	ID    string        `json:"id"`
	Label string        `json:"label"`
	Color palette.Color `json:"color"`
	faint palette.Color // for drops that matter less, if the kind has any
	noun  string        // as in "gem drops"
}

// The text kinds.
const (
	Rare     = "rare"
	Magic    = "magic"
	White    = "white"
	Unique   = "unique"
	Currency = "currency"
	Gem      = "gem"
	Quest    = "quest"
)

// TextKinds are the kinds with their default colours, tuned in game.
var TextKinds = []TextKind{
	{ID: Rare, Label: "Rare", noun: "rare", Color: rgb(240, 216, 128), faint: rgb(176, 160, 104)},
	{ID: Magic, Label: "Magic", noun: "magic", Color: rgb(150, 176, 240), faint: rgb(118, 140, 196)},
	{ID: White, Label: "White", noun: "white", Color: rgb(200, 200, 200)},
	{ID: Unique, Label: "Unique", noun: "unique", Color: rgb(222, 134, 72)},
	{ID: Currency, Label: "Currency", noun: "currency", Color: rgb(232, 222, 202)},
	{ID: Gem, Label: "Gems", noun: "gem", Color: rgb(122, 190, 182)},
	{ID: Quest, Label: "Quest", noun: "quest", Color: rgb(138, 190, 130)},
}

// Accent is a named accent colour.
type Accent struct {
	Name  string        `json:"name"`
	Color palette.Color `json:"color"`
	game  string        // the closest colour the game has for beams and icons
}

// tuned is the red that every accent shade was designed around, in game.
var tuned = rgb(214, 40, 44)

// Accents are the named choices. They all look as bright as the tuned red.
var Accents = []Accent{
	{"red", tuned, "Red"},
	{"orange", asBrightAsTuned(24), "Orange"},
	{"gold", asBrightAsTuned(44), "Yellow"},
	{"green", asBrightAsTuned(130), "Green"},
	{"teal", asBrightAsTuned(178), "Cyan"},
	{"blue", asBrightAsTuned(218), "Blue"},
	{"purple", asBrightAsTuned(275), "Purple"},
	{"pink", asBrightAsTuned(325), "Pink"},
}

// Below this saturation a colour looks grey.
const greyBelow = 0.12

func rgb(r, g, b uint8) palette.Color { return palette.Color{R: r, G: g, B: b} }

func asBrightAsTuned(hue float64) palette.Color {
	_, saturation, _ := tuned.HSL()
	return palette.WithLuminance(hue, saturation, tuned.Luminance())
}

// ParseAccent accepts a name from Accents or a colour like #7b2cbf.
func ParseAccent(text string) (palette.Color, error) {
	names := make([]string, len(Accents))
	for i, a := range Accents {
		if a.Name == strings.ToLower(text) {
			return a.Color, nil
		}
		names[i] = a.Name
	}
	color, err := palette.Parse(text)
	if err != nil {
		return color, fmt.Errorf("unknown accent %q, choose from %s, or give a colour like #7b2cbf", text, strings.Join(names, ", "))
	}
	return color, nil
}

// Check refuses text colours for kinds that do not exist.
func (t Theme) Check() error {
	for id := range t.Text {
		if _, ok := kind(id); !ok {
			return fmt.Errorf("unknown text colour %q", id)
		}
	}
	return nil
}

func kind(id string) (TextKind, bool) {
	for _, k := range TextKinds {
		if k.ID == id {
			return k, true
		}
	}
	return TextKind{}, false
}

// TextColor is the colour for a kind of drop.
func (t Theme) TextColor(id string) palette.Color {
	if color, ok := t.Text[id]; ok {
		return color
	}
	k, _ := kind(id)
	return k.Color
}

// Faint is the quieter text colour, for drops of this kind that matter less.
func (t Theme) Faint(id string) palette.Color {
	k, _ := kind(id)
	return t.Matching(id, k.faint)
}

// Matching adapts a colour that was tuned to go with a kind's default text, such as its border.
func (t Theme) Matching(id string, with palette.Color) palette.Color {
	k, _ := kind(id)
	chosen := t.TextColor(id)
	if chosen == k.Color {
		return with
	}
	return chosen.Scale(total(with) / total(k.Color))
}

func total(c palette.Color) float64 { return float64(c.R) + float64(c.G) + float64(c.B) }

// Shade turns a red that was tuned in game into the same role in the player's accent.
func (t Theme) Shade(red palette.Color) palette.Color {
	if t.Accent == tuned {
		return red
	}
	hue, saturation, _ := red.HSL()
	tunedHue, tunedSaturation, _ := tuned.HSL()
	accentHue, accentSaturation, _ := t.Accent.HSL()

	role := red.Luminance()
	luminance := min(1, role*t.Accent.Luminance()/tuned.Luminance())
	// Backgrounds and dark text stay dark under a bright accent, or labels become unreadable.
	for _, limit := range []struct{ role, most float64 }{{0.006, 0.02}, {0.02, 0.055}, {0.07, 0.11}} {
		if role < limit.role {
			luminance = min(luminance, limit.most)
			break
		}
	}
	return palette.WithLuminance(math.Mod(accentHue+hue-tunedHue+360, 360),
		min(1, saturation*accentSaturation/tunedSaturation), luminance)
}

// GameColor is what the accent becomes on beams and minimap icons.
func (t Theme) GameColor() string { return NearestGameColor(t.Accent) }

// NearestGameColor is the closest colour that the game offers for beams and minimap icons.
func NearestGameColor(color palette.Color) string {
	hue, saturation, _ := color.HSL()
	if saturation < greyBelow {
		return "White"
	}
	nearest, distance := "", math.Inf(1)
	for _, a := range Accents {
		h, _, _ := a.Color.HSL()
		if d := palette.HueDistance(h, hue); d < distance {
			nearest, distance = a.game, d
		}
	}
	return nearest
}
