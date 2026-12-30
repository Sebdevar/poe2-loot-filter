package theme

import (
	"fmt"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
)

// Warnings are sentences about colours that work badly together.
type Warnings struct {
	Accent []string `json:"accent"`
	Text   []string `json:"text"`
}

const (
	// MinContrast is the usual minimum for text.
	MinContrast = 4.5
	lookAlike   = 45 // colour distance below which two texts are easily mixed up
)

// darkLabel is about what a black label looks like in the game.
var darkLabel = rgb(20, 18, 15)

// Warnings checks the theme. None of them stop a filter from working.
func (t Theme) Warnings() Warnings {
	return Warnings{Accent: t.accentWarnings(), Text: t.textWarnings()}
}

func (t Theme) accentWarnings() []string {
	hue, saturation, _ := t.Accent.HSL()
	if t.Accent.Luminance() < 0.035 {
		return []string{"This colour is so dark that borders are hard to see."}
	}
	if saturation < greyBelow {
		return []string{"A grey accent makes your gear look like white items."}
	}
	var near []string
	for _, k := range TextKinds {
		textHue, textSaturation, _ := t.TextColor(k.ID).HSL()
		if k.ID != Currency && k.ID != White && textSaturation > 0.15 && palette.HueDistance(textHue, hue) < 22 {
			near = append(near, k.noun)
		}
	}
	if len(near) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("This is close to the text colour of %s drops, so your gear stands out less.", strings.Join(near, " and "))}
}

func (t Theme) textWarnings() []string {
	var warnings []string
	for _, k := range TextKinds {
		if palette.Contrast(t.TextColor(k.ID), darkLabel) < MinContrast {
			warnings = append(warnings, k.Label+" text is hard to read on dark labels.")
		}
	}
	for i, a := range TextKinds {
		for _, b := range TextKinds[i+1:] {
			if a.ID == White && b.ID == Currency {
				continue // alike by default, and nobody mixes up an orb and a sword
			}
			if palette.Distance(t.TextColor(a.ID), t.TextColor(b.ID)) < lookAlike {
				warnings = append(warnings, fmt.Sprintf("%s and %s look almost the same.", a.Label, strings.ToLower(b.Label)))
			}
		}
	}
	for _, id := range []string{Rare, Magic} {
		if palette.Distance(t.Faint(id), t.TextColor(White)) < lookAlike {
			k, _ := kind(id)
			warnings = append(warnings, k.Label+" drops for other builds look like white gear.")
		}
	}
	return warnings
}
