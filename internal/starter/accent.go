package starter

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Accent is the colour that marks the build's gear. Text colours stay tied to rarity.
type Accent struct {
	Name  string
	Hue   float64 // degrees
	Game  string  // nearest colour the game offers for beams and icons
	Clash string  // what the accent can be confused with, if anything
}

// The template's colours were tuned in game for red. Other accents keep their brightness.
const redHue = 357

// Accents are the named choices.
var Accents = []Accent{
	{Name: "red", Hue: redHue, Game: "Red"},
	{Name: "orange", Hue: 24, Game: "Orange", Clash: "unique items, which are copper"},
	{Name: "gold", Hue: 44, Game: "Yellow", Clash: "rare items, which have gold text"},
	{Name: "green", Hue: 130, Game: "Green", Clash: "quest items, which are green"},
	{Name: "teal", Hue: 178, Game: "Cyan", Clash: "uncut gems, which are teal"},
	{Name: "blue", Hue: 218, Game: "Blue", Clash: "magic items, which have blue text"},
	{Name: "purple", Hue: 275, Game: "Purple"},
	{Name: "pink", Hue: 325, Game: "Pink"},
}

// ParseAccent accepts a name from Accents or a colour like #7b2cbf, of which only the hue is used.
func ParseAccent(text string) (Accent, error) {
	names := make([]string, len(Accents))
	for i, a := range Accents {
		if a.Name == strings.ToLower(text) {
			return a, nil
		}
		names[i] = a.Name
	}
	code, isCode := strings.CutPrefix(text, "#")
	value, err := strconv.ParseUint(code, 16, 32)
	if !isCode || len(code) != 6 || err != nil {
		return Accent{}, fmt.Errorf("unknown accent %q, choose from %s, or give a colour like #7b2cbf", text, strings.Join(names, ", "))
	}
	hue, saturation, _ := toHSL([3]float64{float64(value >> 16), float64(value >> 8 & 255), float64(value & 255)})
	if saturation < 0.15 {
		return Accent{}, fmt.Errorf("%s is nearly grey, so it cannot work as an accent", text)
	}
	nearest := Accents[0]
	for _, a := range Accents {
		if hueDistance(a.Hue, hue) < hueDistance(nearest.Hue, hue) {
			nearest = a
		}
	}
	return Accent{Name: strings.ToLower(text), Hue: hue, Game: nearest.Game, Clash: nearest.Clash}, nil
}

func hueDistance(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, 360-d)
}

// shade turns one of the template's reds into the accent, at the same saturation and brightness.
func (a Accent) shade(r, g, b int) string {
	turn := a.Hue - redHue
	if turn != 0 {
		red := [3]float64{float64(r), float64(g), float64(b)}
		hue, saturation, _ := toHSL(red)
		hue = math.Mod(hue+turn+360, 360)
		low, high := 0.0, 1.0
		for range 20 {
			middle := (low + high) / 2
			if luminance(fromHSL(hue, saturation, middle)) < luminance(red) {
				low = middle
			} else {
				high = middle
			}
		}
		c := fromHSL(hue, saturation, high)
		r, g, b = int(math.Round(c[0])), int(math.Round(c[1])), int(math.Round(c[2]))
	}
	return fmt.Sprintf("%d %d %d", r, g, b)
}

// toHSL converts a colour of 0 to 255 per channel to degrees and two fractions.
func toHSL(c [3]float64) (hue, saturation, lightness float64) {
	r, g, b := c[0]/255, c[1]/255, c[2]/255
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

func fromHSL(hue, saturation, lightness float64) [3]float64 {
	var c [3]float64
	for i, offset := range []float64{0, 8, 4} {
		k := math.Mod(offset+hue/30, 12)
		c[i] = 255 * (lightness - saturation*min(lightness, 1-lightness)*max(-1, min(k-3, 9-k, 1)))
	}
	return c
}

// luminance is how bright a colour looks, from 0 to 1 (WCAG definition).
func luminance(c [3]float64) float64 {
	var sum float64
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		v := c[i] / 255
		if v <= 0.04045 {
			v /= 12.92
		} else {
			v = math.Pow((v+0.055)/1.055, 2.4)
		}
		sum += weight * v
	}
	return sum
}
