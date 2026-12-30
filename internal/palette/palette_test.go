package palette

import (
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	c, err := Parse("#D6282c")
	if err != nil || c != (Color{214, 40, 44}) || c.String() != "#d6282c" {
		t.Errorf("got %v, %v", c, err)
	}
	for _, text := range []string{"", "red", "d6282c", "#d6282", "#gggggg", "#+12345"} {
		if _, err := Parse(text); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}

func TestContrast(t *testing.T) {
	black, white := Color{}, Color{255, 255, 255}
	if got := Contrast(black, white); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white: got %f", got)
	}
	if got := Contrast(white, white); got != 1 {
		t.Errorf("white on white: got %f", got)
	}
}

func TestHSLRoundTrip(t *testing.T) {
	for _, c := range []Color{{}, {255, 255, 255}, {214, 40, 44}, {20, 200, 90}, {118, 140, 196}, {128, 128, 128}} {
		h, s, l := c.HSL()
		if got := fromHSL(h, s, l); Distance(got, c) > 2 {
			t.Errorf("%v came back as %v", c, got)
		}
	}
}

func TestWithLuminance(t *testing.T) {
	for hue := 0.0; hue < 360; hue += 30 {
		if got := WithLuminance(hue, 0.7, 0.15).Luminance(); math.Abs(got-0.15) > 0.01 {
			t.Errorf("hue %.0f: got %f", hue, got)
		}
	}
}

func TestOverAndScale(t *testing.T) {
	white := Color{255, 255, 255}
	if white.Over(Color{}, 255) != white || white.Over(Color{}, 0) != (Color{}) {
		t.Error("Over ignores alpha")
	}
	if got := white.Scale(0.5); got.R != got.B {
		t.Errorf("scaling white gave a tint: %v", got)
	}
	if got := (Color{200, 100, 0}).Scale(2); Distance(got, Color{255, 128, 0}) > 1 {
		t.Errorf("got %v, want the hue kept at the limit", got)
	}
}

func TestHueDistance(t *testing.T) {
	if got := HueDistance(350, 10); got != 20 {
		t.Errorf("got %f", got)
	}
}
