// Package maker is everything the web page can ask for. The page only draws the answers:
// colours, rules and warnings are decided here, by the same code as the command line.
package maker

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/look"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// Maker answers the page's requests.
type Maker struct{ data *gamedata.Data }

// New needs the game data to simulate drops.
func New(data *gamedata.Data) Maker { return Maker{data} }

// Choice is something to pick, with the words to show for it.
type Choice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Options is all that a player can choose, and the settings to begin with.
type Options struct {
	Weapons  []string         `json:"weapons"`
	OffHands []string         `json:"offHands"`
	Defences []Choice         `json:"defences"`
	Hide     []Choice         `json:"hide"`
	Accents  []theme.Accent   `json:"accents"`
	Text     []theme.TextKind `json:"text"`
	Start    starter.Settings `json:"start"`
	Data     string           `json:"data"` // version of the game data
}

// Drop is one label in the preview.
type Drop struct {
	Name    string     `json:"name"`
	Group   string     `json:"group"`
	Caption string     `json:"caption"`
	Hidden  bool       `json:"hidden"`
	Label   look.Label `json:"label"`
}

// Preview is what a filter does with typical drops.
type Preview struct {
	Drops    []Drop         `json:"drops"`
	Warnings theme.Warnings `json:"warnings"`
	Summary  string         `json:"summary"`
	Missing  string         `json:"missing"` // what to choose before downloading, if anything
}

// File is a finished filter.
type File struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

var hideLabels = map[string]string{
	starter.HideNothing:          "Nothing",
	starter.HideWhite:            "Plain white gear",
	starter.HideWhiteAndOffBuild: "Plain white gear, and plain magic gear for other builds",
}

// Options lists the choices.
func (m Maker) Options() Options {
	options := Options{
		Weapons: starter.Weapons, OffHands: starter.OffHands, Accents: theme.Accents, Text: theme.TextKinds,
		Data: m.data.Version,
		Start: starter.Settings{
			Name: "my-filter", Gear: []string{}, Defences: []string{}, Hide: starter.HideWhiteAndOffBuild,
			Icon: "Diamond", Theme: theme.Theme{Accent: theme.Accents[0].Color},
		},
	}
	for _, id := range starter.Defences {
		words := strings.ReplaceAll(strings.ReplaceAll(id, "-", " "), "+", " and ")
		options.Defences = append(options.Defences, Choice{id, capital(words)})
	}
	for i := len(starter.HideLevels) - 1; i >= 0; i-- { // the safest first
		id := starter.HideLevels[i]
		options.Hide = append(options.Hide, Choice{id, hideLabels[id]})
	}
	return options
}

// Preview runs typical drops through the filter that these settings give.
func (m Maker) Preview(s starter.Settings) (Preview, error) {
	text, err := starter.Text(s)
	if err != nil {
		return Preview{}, err
	}
	preview := Preview{Warnings: s.Theme.Warnings(), Summary: "Hides nothing."}
	if s.Hide != starter.HideNothing {
		hidden := hideLabels[s.Hide]
		preview.Summary = "Hides " + strings.ToLower(hidden[:1]) + hidden[1:] + ". Shows everything else."
	}
	if err := s.CheckComplete(); err != nil {
		preview.Missing = capital(err.Error()) + "."
	}
	for _, sample := range starter.Samples(s, m.data) {
		got, err := filter.Explain(text, sample.Item, m.data)
		if err != nil {
			return Preview{}, err
		}
		name := sample.Item["BaseType"]
		if sample.Item["Quality"] != "" {
			name = "Superior " + name // as the game does
		}
		class := m.data.Items[sample.Item["BaseType"]].Classes[0]
		preview.Drops = append(preview.Drops, Drop{
			Name: name, Group: sample.Group, Caption: sample.Caption, Hidden: got.Result() == "Hide",
			Label: look.Of(got.Styles, sample.Item["Rarity"], class),
		})
	}
	return preview, nil
}

// Download gives the finished filter, after the same checks as a build.
func (m Maker) Download(s starter.Settings) (File, error) {
	text, err := starter.Checked(s, m.data)
	if err != nil {
		return File{}, err
	}
	header := fmt.Sprintf("# Made with poe2-loot-filter, for game data %s.\n\n", m.data.Version)
	return File{Name: s.Name + ".filter", Text: header + text}, nil
}

// Call runs a request by name, with settings as JSON. The answer is JSON too:
// {"value": ...} or {"error": "..."}.
func (m Maker) Call(name, settings string) string {
	value, err := m.call(name, settings)
	answer := map[string]any{"value": value}
	if err != nil {
		answer = map[string]any{"error": err.Error()}
	}
	raw, err := json.Marshal(answer)
	if err != nil {
		return `{"error": "the answer could not be written"}`
	}
	return string(raw)
}

func (m Maker) call(name, settings string) (any, error) {
	if name == "options" {
		return m.Options(), nil
	}
	var s starter.Settings
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		return nil, fmt.Errorf("reading the settings: %w", err)
	}
	switch name {
	case "preview":
		return m.Preview(s)
	case "download":
		return m.Download(s)
	}
	return nil, errors.New("unknown request " + name)
}

func capital(text string) string { return strings.ToUpper(text[:1]) + text[1:] }
