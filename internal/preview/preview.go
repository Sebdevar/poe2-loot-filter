// Package preview draws how a filter's labels look, as a web page.
// It approximates the game: the font and the lighting differ.
package preview

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

//go:embed page.html
var page string

var pageTemplate = template.Must(template.New("page").Parse(page))

// Look is a filter to draw, with the name to show above it.
type Look struct {
	Name string
	Text string
}

var otherGear = []string{
	"Body Armours", "Helmets", "Gloves", "Boots", "Rings", "Amulets", "Belts", "Jewels", "Charms", "Life Flasks", "Mana Flasks",
}

type label struct {
	Text, Why string
	Hidden    bool
	Style     template.CSS
}

type sample struct {
	item  filter.Item
	block int // line of the block it was picked for
}

// Render draws every look side by side. Ground is an optional picture to put behind the labels.
func Render(looks []Look, ground string, data *gamedata.Data) ([]byte, error) {
	var samples []sample
	for _, look := range looks {
		var err error
		if samples, err = pick(samples, look.Text, data); err != nil {
			return nil, fmt.Errorf("%s: %w", look.Name, err)
		}
	}
	slices.SortStableFunc(samples, func(a, b sample) int { return a.block - b.block })
	view := struct {
		Grounds []template.CSS
		Looks   []struct {
			Name   string
			Labels []label
		}
	}{Grounds: []template.CSS{
		"background: linear-gradient(115deg, #15130f, #2a251c 40%, #1a1712 70%, #30291d)",
		"background: linear-gradient(115deg, #6b5638, #8a7049 40%, #5d4b31 70%, #7d6541)",
	}}
	if ground != "" {
		raw, err := os.ReadFile(ground)
		if err != nil {
			return nil, err
		}
		kind := http.DetectContentType(raw)
		if !strings.HasPrefix(kind, "image/") {
			return nil, fmt.Errorf("%s is not a picture", ground)
		}
		view.Grounds = []template.CSS{template.CSS(fmt.Sprintf(
			"background: url(data:%s;base64,%s) center / cover", kind, base64.StdEncoding.EncodeToString(raw)))}
	}
	for _, look := range looks {
		var labels []label
		for _, s := range samples {
			got, err := filter.Explain(look.Text, s.item, data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", look.Name, err)
			}
			name := s.item["BaseType"]
			if s.item["Quality"] != "" {
				name = "Superior " + name // as the game does
			}
			l := label{Text: name, Why: "no rule", Hidden: got.Result() == "Hide", Style: css(got.Styles, s.item["Rarity"])}
			if n := len(got.Blocks); n > 0 {
				l.Why = strings.TrimSpace(got.Blocks[n-1].Comment)
			}
			labels = append(labels, l)
		}
		view.Looks = append(view.Looks, struct {
			Name   string
			Labels []label
		}{look.Name, labels})
	}
	var out bytes.Buffer
	err := pageTemplate.Execute(&out, view)
	return out.Bytes(), err
}

// pick adds samples until every block that something can reach has one.
func pick(samples []sample, text string, data *gamedata.Data) ([]sample, error) {
	covered := map[int]bool{}
	decider := func(item filter.Item) (int, error) {
		got, err := filter.Explain(text, item, data)
		if err != nil || len(got.Blocks) == 0 {
			return 0, err
		}
		return got.Blocks[len(got.Blocks)-1].Line, nil
	}
	for _, s := range samples {
		line, err := decider(s.item)
		if err != nil {
			return nil, err
		}
		covered[line] = true
	}
	delete(covered, 0) // no block matched
	blocks := len(filter.Parse(text).Blocks)
	for _, extra := range []filter.Item{
		{"Rarity": "Rare"}, {"Rarity": "Magic"}, {"Rarity": "Normal"}, {"Rarity": "Unique"},
		{"Rarity": "Magic", "Sockets": "1"}, {"Rarity": "Magic", "Quality": "5"},
		{"Rarity": "Normal", "Sockets": "1"}, {"Rarity": "Normal", "Quality": "5"},
	} {
		for _, name := range data.ItemNames {
			if len(covered) == blocks {
				return samples, nil
			}
			base := data.Items[name]
			// Only gear comes in rarities, and removed items no longer drop.
			_, removed := data.Removed[name]
			gear := slices.Contains(starter.GearClasses, base.Classes[0]) || slices.Contains(otherGear, base.Classes[0])
			if removed || extra["Rarity"] != "Normal" && !gear {
				continue
			}
			item := filter.Item{"BaseType": name}
			for property, value := range extra {
				item[property] = value
			}
			line, err := decider(item)
			if err != nil {
				return nil, err
			}
			if line > 0 && !covered[line] {
				samples = append(samples, sample{item, line})
				covered[line] = true
			}
		}
	}
	return samples, nil
}

// css turns filter actions into a style. Missing ones get roughly the game's default look.
func css(styles []filter.Style, rarity string) template.CSS {
	size, text, border, background := 32, "200, 200, 200", "transparent", "rgba(0, 0, 0, 0.73)"
	switch rarity {
	case "Magic":
		text = "136, 136, 255"
	case "Rare":
		text = "255, 255, 119"
	case "Unique":
		text = "175, 96, 37"
	}
	text = "rgb(" + text + ")"
	for _, s := range styles {
		switch s.Keyword {
		case "SetFontSize":
			if n, err := strconv.Atoi(s.Value); err == nil {
				size = n
			}
		case "SetTextColor":
			text = colour(s.Value)
		case "SetBorderColor":
			border = colour(s.Value)
		case "SetBackgroundColor":
			background = colour(s.Value)
		}
	}
	return template.CSS(fmt.Sprintf("font-size: %dpx; color: %s; border-color: %s; background: %s", size*72/100, text, border, background))
}

func colour(value string) string {
	var c [4]int
	c[3] = 255
	for i, part := range strings.Fields(value) {
		if i < len(c) {
			c[i], _ = strconv.Atoi(part)
		}
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", c[0], c[1], c[2], float64(c[3])/255)
}
