package theme

import (
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
)

func TestTunedRedIsUntouched(t *testing.T) {
	for _, red := range []palette.Color{tuned, rgb(58, 4, 10), rgb(132, 8, 16)} {
		if got := (Theme{Accent: tuned}).Shade(red); got != red {
			t.Errorf("%v became %v", red, got)
		}
	}
}

func TestShadeUsesTheWholeColour(t *testing.T) {
	shade := func(accent string) palette.Color {
		c, err := palette.Parse(accent)
		if err != nil {
			t.Fatal(err)
		}
		return Theme{Accent: c}.Shade(tuned)
	}
	bright, dark, grey := shade("#8040ff"), shade("#301860"), shade("#808080")
	if dark.Luminance() >= bright.Luminance() {
		t.Error("a darker accent did not give a darker border")
	}
	if grey.R != grey.B {
		t.Errorf("a grey accent gave a tint: %v", grey)
	}
}

func TestParseAccent(t *testing.T) {
	for text, game := range map[string]string{"Purple": "Purple", "#7b2cbf": "Purple", "#1060d0": "Blue", "#ff0000": "Red", "#808080": "White"} {
		if got, err := ParseAccent(text); err != nil || (Theme{Accent: got}).GameColor() != game {
			t.Errorf("%s: got %v, %v, want %s", text, got, err, game)
		}
	}
	for _, text := range []string{"", "mud", "7b2cbf", "#12345", "#gggggg"} {
		if _, err := ParseAccent(text); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}

func TestQuieterTextFollowsTheChoice(t *testing.T) {
	plain := Theme{Accent: tuned}
	if got := plain.Faint(Rare); got != rgb(176, 160, 104) {
		t.Errorf("default changed: %v", got)
	}
	pink := Theme{Accent: tuned, Text: map[string]palette.Color{Rare: rgb(255, 154, 213)}}
	if got := pink.Faint(Rare); got.G >= got.R || got.Luminance() >= pink.TextColor(Rare).Luminance() {
		t.Errorf("got %v, want a dimmer pink", got)
	}
	if err := (Theme{Text: map[string]palette.Color{"mud": tuned}}).Check(); err == nil {
		t.Error("accepted an unknown kind")
	}
}

func TestWarnings(t *testing.T) {
	accent := func(name string) palette.Color {
		c, err := ParseAccent(name)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	text := func(kind string, c palette.Color) map[string]palette.Color { return map[string]palette.Color{kind: c} }
	for name, test := range map[string]struct {
		theme Theme
		want  string // empty for no warnings
	}{
		"red":              {Theme{Accent: tuned}, ""},
		"purple":           {Theme{Accent: accent("purple")}, ""},
		"pink":             {Theme{Accent: accent("pink")}, ""},
		"blue":             {Theme{Accent: accent("blue")}, "magic drops"},
		"teal":             {Theme{Accent: accent("teal")}, "gem drops"},
		"black":            {Theme{}, "so dark"},
		"grey":             {Theme{Accent: accent("#909090")}, "white items"},
		"dark text":        {Theme{Accent: tuned, Text: text(Magic, rgb(20, 20, 90))}, "Magic text is hard to read"},
		"twins":            {Theme{Accent: tuned, Text: text(Rare, rgb(222, 134, 72))}, "Rare and unique look almost the same"},
		"rares like white": {Theme{Accent: tuned, Text: text(Rare, rgb(255, 255, 255))}, "look like white gear"},
	} {
		got := test.theme.Warnings()
		all := strings.Join(append(got.Accent, got.Text...), " ")
		if (test.want == "") != (all == "") || !strings.Contains(all, test.want) {
			t.Errorf("%s: got %q, want %q", name, all, test.want)
		}
	}
}
