// Package look works out how a drop's label is drawn. It approximates the game.
package look

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
)

// Paint is a colour that can be see-through.
type Paint struct {
	palette.Color
	Alpha uint8
}

// CSS is the paint as a web page writes it.
func (p Paint) CSS() string {
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", p.R, p.G, p.B, float64(p.Alpha)/255)
}

// MarshalText implements encoding.TextMarshaler, instead of the colour's own method.
func (p Paint) MarshalText() ([]byte, error) { return []byte(p.CSS()), nil }

// Label is what the player sees on the ground.
type Label struct {
	Size       int    `json:"size"`
	Text       Paint  `json:"text"`
	Border     Paint  `json:"border"`
	Background Paint  `json:"background"`
	Beam       string `json:"beam"` // a colour name of the game, empty for none
}

func solid(r, g, b uint8) Paint { return Paint{palette.Color{R: r, G: g, B: b}, 255} }

// Of applies a filter's styles to the game's default look for an item.
func Of(styles []filter.Style, rarity, class string) Label {
	label := Label{Size: 32, Text: solid(200, 200, 200), Background: Paint{Alpha: 186}}
	switch {
	case rarity == "Magic":
		label.Text = solid(136, 136, 255)
	case rarity == "Rare":
		label.Text = solid(255, 255, 119)
	case rarity == "Unique":
		label.Text = solid(175, 96, 37)
	case class == "Stackable Currency":
		label.Text = solid(170, 158, 130)
	}
	for _, s := range styles {
		switch s.Keyword {
		case "SetFontSize":
			if n, err := strconv.Atoi(s.Value); err == nil {
				label.Size = n
			}
		case "SetTextColor":
			label.Text = paint(s.Value)
		case "SetBorderColor":
			label.Border = paint(s.Value)
		case "SetBackgroundColor":
			label.Background = paint(s.Value)
		case "PlayEffect":
			label.Beam, _, _ = strings.Cut(s.Value, " ")
		}
	}
	return label
}

func paint(value string) Paint {
	c := [4]uint8{3: 255}
	for i, part := range strings.Fields(value) {
		if n, err := strconv.ParseUint(part, 10, 8); err == nil && i < len(c) {
			c[i] = uint8(n)
		}
	}
	return Paint{palette.Color{R: c[0], G: c[1], B: c[2]}, c[3]}
}
