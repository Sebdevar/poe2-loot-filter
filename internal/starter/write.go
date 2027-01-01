package starter

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
)

func (s section) written() []block {
	return slices.DeleteFunc(slices.Clone(s.blocks), func(b block) bool { return b.omit })
}

// text writes the section in the game's filter syntax.
func (s section) text() string {
	var parts []string
	if len(s.notes) > 0 {
		parts = append(parts, "# "+strings.Join(s.notes, "\n# ")+"\n")
	}
	for _, b := range s.written() {
		parts = append(parts, b.text())
	}
	return strings.Join(parts, "\n")
}

func (b block) text() string {
	kind := "Show"
	if b.hide {
		kind = "Hide"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s # %s\n", kind, b.comment)
	lines := b.when
	if !b.hide { // a hidden drop has no look
		lines = slices.Concat(b.when, b.style.actions())
	}
	for _, line := range lines {
		out.WriteString("    " + line + "\n")
	}
	return out.String()
}

func (s style) actions() []string {
	var lines []string
	add := func(format string, values ...any) { lines = append(lines, fmt.Sprintf(format, values...)) }
	if s.size > 0 {
		add("SetFontSize %d", s.size)
	}
	if s.text != nil {
		add("SetTextColor %s", channels(*s.text))
	}
	if s.border != nil {
		add("SetBorderColor %s", channels(*s.border))
	}
	if s.background != nil {
		add("SetBackgroundColor %s %d", channels(s.background.color), s.background.alpha)
	}
	if s.sound.id > 0 {
		add("PlayAlertSound %d %d", s.sound.id, s.sound.volume)
	}
	if s.beam != "" {
		add("PlayEffect %s", s.beam)
	}
	if s.icon.shape != "" {
		add("MinimapIcon %d %s %s", s.icon.size, s.icon.color, s.icon.shape)
	}
	return lines
}

func channels(c palette.Color) string { return fmt.Sprintf("%d %d %d", c.R, c.G, c.B) }
