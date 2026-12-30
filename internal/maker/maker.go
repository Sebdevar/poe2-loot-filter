// Package maker is everything the web page can ask for. The page only draws the answers:
// colours, rules and warnings are decided here, by the same code as the command line.
package maker

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/look"
	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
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
	Weapons    []string         `json:"weapons"`
	OffHands   []string         `json:"offHands"`
	Defences   []Choice         `json:"defences"`
	Hide       []Choice         `json:"hide"`
	Accents    []theme.Accent   `json:"accents"`
	Text       []theme.TextKind `json:"text"`
	Start      starter.Settings `json:"start"`
	Editor     Editor           `json:"editor"`
	Treatments []Choice         `json:"treatments"` // for a single item
	Data       string           `json:"data"`       // version of the game data
}

// Editor is what can be changed about a single look.
type Editor struct {
	Size   starter.Range `json:"size"`
	Solid  starter.Range `json:"solid"`
	Sound  starter.Range `json:"sound"`
	Volume starter.Range `json:"volume"`
	Beams  []Choice      `json:"beams"`
	Icons  []Choice      `json:"icons"`
}

// Look is everything about one kind of drop, ready to edit.
type Look struct {
	Title    string         `json:"title"`
	Values   starter.Change `json:"values"`
	Changed  bool           `json:"changed"`
	Warnings []string       `json:"warnings"`
	Items    []string       `json:"items"` // for currency groups, what is in it
}

// Drop is one label in the preview.
type Drop struct {
	Look    string     `json:"look"`
	Name    string     `json:"name"`
	Group   string     `json:"group"`
	Caption string     `json:"caption"`
	Hidden  bool       `json:"hidden"`
	Label   look.Label `json:"label"`
}

// Preview is what a filter does with typical drops.
type Preview struct {
	Drops      []Drop            `json:"drops"`
	Looks      map[string]Look   `json:"looks"`
	Warnings   theme.Warnings    `json:"warnings"`
	Summary    string            `json:"summary"`
	Treatments map[string]string `json:"treatments"` // of single items, unless there is nothing special
	Changed    []string          `json:"changed"`    // the items that the player treats differently
	Missing    string            `json:"missing"`    // what to choose before downloading, if anything
}

// Found is an item that matches a search.
type Found struct {
	Name  string `json:"name"`
	Class string `json:"class"`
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

var beamLabels = map[string]string{
	starter.BeamNone: "None", starter.BeamShort: "As it lands", starter.BeamAlways: "Always",
}

var treatmentLabels = map[string]string{
	starter.LookJackpot:  "Jackpot currency",
	starter.LookValuable: "Valuable currency",
	starter.LookCrafting: "Currency for crafting",
	starter.TreatOwn:     "Give it its own look",
	starter.TreatHide:    "Hide it",
	starter.TreatNormal:  "Nothing special",
}

// Options lists the choices.
func (m Maker) Options() Options {
	options := Options{
		Weapons: starter.Weapons, OffHands: starter.OffHands, Accents: theme.Accents, Text: theme.TextKinds,
		Data: m.data.Version,
		Start: starter.Settings{
			Name: "my-filter", Gear: []string{}, Defences: []string{}, Hide: starter.HideWhiteAndOffBuild,
			Icon: "Diamond", Theme: theme.Theme{Accent: theme.Accents[0].Color, Text: map[string]palette.Color{}},
			Changes: map[string]starter.Change{}, Items: map[string]string{},
		},
		Editor: Editor{
			Size: starter.Sizes, Solid: starter.Solids, Sound: starter.Sounds, Volume: starter.Volumes,
			Icons: []Choice{{starter.NoIcon, "None"}},
		},
	}
	for _, id := range starter.Treatments {
		options.Treatments = append(options.Treatments, Choice{id, treatmentLabels[id]})
	}
	for _, id := range starter.Beams {
		options.Editor.Beams = append(options.Editor.Beams, Choice{id, beamLabels[id]})
	}
	for _, shape := range filter.Shapes {
		label := shape
		if shape == "UpsideDownHouse" {
			label = "Upside down house"
		}
		options.Editor.Icons = append(options.Editor.Icons, Choice{shape, label})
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
	preview := Preview{Looks: looks(s), Warnings: s.Theme.Warnings()}
	preview.Summary = summary(preview.Looks)
	preview.Changed, preview.Treatments = s.ChangedItems(), map[string]string{}
	for _, items := range append(slices.Collect(maps.Values(s.GroupItems())), preview.Changed) {
		for _, name := range items {
			preview.Treatments[name] = s.Treatment(name)
		}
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
			Look: sample.Look, Name: name, Group: sample.Group, Caption: sample.Caption, Hidden: got.Result() == "Hide",
			Label: look.Of(got.Styles, sample.Item["Rarity"], class),
		})
	}
	return preview, nil
}

func looks(s starter.Settings) map[string]Look {
	described, groups := map[string]Look{}, s.GroupItems()
	for id, values := range starter.Looks(s) {
		_, changed := s.Changes[id]
		described[id] = Look{starter.LookName(id), values, changed, lookWarnings(s, id, values), groups[id]}
	}
	return described
}

// The darkest and lightest ground a label is likely to lie on.
var grounds = []palette.Color{{R: 60, G: 50, B: 35}, {R: 140, G: 115, B: 78}}

func lookWarnings(s starter.Settings, id string, look starter.Change) []string {
	if !*look.Show {
		item, _ := strings.CutPrefix(id, "item:")
		if id == starter.LookPlainMagic || id == starter.LookPlainWhite || s.Items[item] == starter.TreatHide {
			return nil // hidden on purpose
		}
		return []string{"You will not see these at all. Making them small is safer."}
	}
	for _, ground := range grounds {
		behind := look.Background.Over(ground, uint8(*look.Solid*255/100))
		if palette.Contrast(*look.Text, behind) < theme.MinContrast {
			return []string{"The text is hard to read on some ground. Try a lighter or darker text, or a more solid background."}
		}
	}
	return nil
}

func summary(looks map[string]Look) string {
	var hidden []string
	for id, look := range looks {
		if *look.Values.Show {
			continue
		}
		title := look.Title
		if !strings.HasPrefix(id, "item:") { // item names keep their capitals
			title = strings.ToLower(title[:1]) + title[1:]
		}
		hidden = append(hidden, title)
	}
	if len(hidden) == 0 {
		return "Hides nothing."
	}
	slices.Sort(hidden)
	return "Hides: " + strings.Join(hidden, "; ") + ". Shows everything else."
}

const maxFound = 60

// Search lists items that can have a rule of their own.
func (m Maker) Search(text string) []Found {
	found := []Found{}
	if strings.TrimSpace(text) == "" {
		return found
	}
	for _, name := range m.data.Find(strings.TrimSpace(text)) {
		_, removed := m.data.Removed[name]
		if !removed && starter.ValidItemName(name) && len(found) < maxFound {
			found = append(found, Found{name, m.data.Items[name].Classes[0]})
		}
	}
	return found
}

// Download gives the finished filter, after the same checks as a build. Reopen can read it again.
func (m Maker) Download(s starter.Settings) (File, error) {
	text, err := starter.Checked(s, m.data)
	if err != nil {
		return File{}, err
	}
	header := fmt.Sprintf("# Made with poe2-loot-filter, for game data %s.\n\n", m.data.Version)
	if text, err = withSettings(header+text, s); err != nil {
		return File{}, err
	}
	return File{Name: s.Name + ".filter", Text: text}, nil
}

// Call runs a request by name. Its input is JSON: the settings, a text, or a CheckRequest. The answer is JSON too:
// {"value": ...} or {"error": "..."}.
func (m Maker) Call(name, input string) string {
	value, err := m.call(name, input)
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

func (m Maker) call(name, input string) (any, error) {
	if name == "options" {
		return m.Options(), nil
	}
	if name == "restore" {
		return m.Restore([]byte(input))
	}
	if name == "search" || name == "reopen" {
		var text string
		if err := json.Unmarshal([]byte(input), &text); err != nil {
			return nil, fmt.Errorf("reading the text: %w", err)
		}
		if name == "reopen" {
			return m.Reopen(text)
		}
		return m.Search(text), nil
	}
	if name == "check" {
		var request CheckRequest
		if err := json.Unmarshal([]byte(input), &request); err != nil {
			return nil, fmt.Errorf("reading the item: %w", err)
		}
		return m.Check(request)
	}
	var s starter.Settings
	if err := json.Unmarshal([]byte(input), &s); err != nil {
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
