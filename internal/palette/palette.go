// Package palette does colour arithmetic: brightness, contrast and matching shades.
package palette

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Color is an opaque colour. As text it looks like #d6282c.
type Color struct{ R, G, B uint8 }

// Parse reads a colour like #d6282c.
func Parse(text string) (Color, error) {
	code, ok := strings.CutPrefix(text, "#")
	value, err := strconv.ParseUint(code, 16, 32)
	if !ok || len(code) != 6 || err != nil {
		return Color{}, fmt.Errorf("%q is not a colour like #d6282c", text)
	}
	return Color{uint8(value >> 16), uint8(value >> 8), uint8(value)}, nil
}

func (c Color) String() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// MarshalText implements encoding.TextMarshaler.
func (c Color) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler.
func (c *Color) UnmarshalText(text []byte) (err error) {
	*c, err = Parse(string(text))
	return err
}

// Luminance is how bright the colour looks, from 0 to 1 (WCAG definition).
func (c Color) Luminance() float64 {
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// Contrast is 1 for equal brightness and 21 for black on white. Text needs about 4.5.
func Contrast(a, b Color) float64 {
	x, y := a.Luminance(), b.Luminance()
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// Distance is how far two colours are apart, from 0 to about 441.
func Distance(a, b Color) float64 {
	square := func(x, y uint8) float64 { d := float64(x) - float64(y); return d * d }
	return math.Sqrt(square(a.R, b.R) + square(a.G, b.G) + square(a.B, b.B))
}

// Over lays the colour on a ground. An alpha of 255 hides the ground.
func (c Color) Over(ground Color, alpha uint8) Color {
	a := float64(alpha) / 255
	mix := func(top, bottom uint8) uint8 { return channel(float64(top)*a + float64(bottom)*(1-a)) }
	return Color{mix(c.R, ground.R), mix(c.G, ground.G), mix(c.B, ground.B)}
}

// Scale makes the colour darker, or lighter up to its limit, without tinting it.
func (c Color) Scale(factor float64) Color {
	factor = min(factor, 255/max(1, float64(max(c.R, c.G, c.B))))
	return Color{channel(float64(c.R) * factor), channel(float64(c.G) * factor), channel(float64(c.B) * factor)}
}

// HSL returns the hue in degrees, and saturation and lightness from 0 to 1.
func (c Color) HSL() (hue, saturation, lightness float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	high, low := max(r, g, b), min(r, g, b)
	lightness = (high + low) / 2
	spread := high - low
	if spread == 0 {
		return 0, 0, lightness
	}
	saturation = spread / (1 - math.Abs(2*lightness-1))
	switch high {
	case r:
		hue = math.Mod((g-b)/spread+6, 6)
	case g:
		hue = (b-r)/spread + 2
	default:
		hue = (r-g)/spread + 4
	}
	return hue * 60, saturation, lightness
}

// WithLuminance finds the colour of this hue and saturation that looks as bright as asked.
func WithLuminance(hue, saturation, luminance float64) Color {
	low, high := 0.0, 1.0
	for range 20 {
		middle := (low + high) / 2
		if fromHSL(hue, saturation, middle).Luminance() < luminance {
			low = middle
		} else {
			high = middle
		}
	}
	return fromHSL(hue, saturation, high)
}

// HueDistance is the angle between two hues, from 0 to 180.
func HueDistance(a, b float64) float64 {
	d := math.Abs(math.Mod(a-b, 360))
	return min(d, 360-d)
}

func fromHSL(hue, saturation, lightness float64) Color {
	at := func(offset float64) uint8 {
		k := math.Mod(offset+hue/30, 12)
		return channel(255 * (lightness - saturation*min(lightness, 1-lightness)*max(-1, min(k-3, 9-k, 1))))
	}
	return Color{at(0), at(8), at(4)}
}

func channel(value float64) uint8 { return uint8(math.Round(min(255, max(0, value)))) }
