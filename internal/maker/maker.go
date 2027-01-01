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
	Characters []starter.Character `json:"characters"`
	Weapons    []string            `json:"weapons"`
	OffHands   []string            `json:"offHands"`
	Defences   []Choice            `json:"defences"`
	Rarities   []Rarity            `json:"rarities"`
	Kinds      []starter.Kind      `json:"kinds"`
	Levels     starter.Range       `json:"levels"` // for areas and items
	Steps      []starter.Step      `json:"steps"`  // how much to hide
	Accents    []theme.Accent      `json:"accents"`
	Text       []theme.TextKind    `json:"text"`
	Start      starter.Settings    `json:"start"`
	Editor     Editor              `json:"editor"`
	Treatments []Choice            `json:"treatments"` // for a single item
	Usual      map[string]string   `json:"usual"`      // the default treatments, unless that is nothing special
	Data       string              `json:"data"`       // version of the game data
}

// Rarity is one that items can have.
type Rarity struct {
	Choice
	Levels bool `json:"levels"` // whether levels can hide it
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
	Items    []string       `json:"items"`  // for currency groups, what is in it
	Shared   *Choice        `json:"shared"` // the look this one starts from, if several kinds of item share it
}

// Drop is one label in the preview.
type Drop struct {
	Look    string     `json:"look"` // the one to edit
	Kind    string     `json:"kind"` // with the rarity, what decides whether it shows; empty if the look does
	Rarity  string     `json:"rarity"`
	Name    string     `json:"name"`
	Item    string     `json:"item"` // the base type, if the drop stands for itself and not for a kind of item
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
	Step       string            `json:"step"` // how much it hides, or empty for the player's own mix
	Improved   Improved          `json:"improved"`
	Treatments map[string]string `json:"treatments"` // of single items, unless there is nothing special
	Changed    []string          `json:"changed"`    // the items that the player treats differently
	Missing    string            `json:"missing"`    // what the build still needs, if anything
	Problem    string            `json:"problem"`    // what stops the download, if anything

	Kinds      map[string]KindState `json:"kinds"`
	UsesLevels bool                 `json:"usesLevels"` // where an item drops matters
	Beyond     string               `json:"beyond"`     // the simplest level of the page that shows all changes, or empty for Basic
}

// Improved is what the filter does with white and magic gear that has sockets or quality.
type Improved struct {
	Text  string   `json:"text"`
	Looks []Choice `json:"looks"` // to edit
}

// KindState is what the filter does with one kind of item.
type KindState struct {
	Show    map[string]bool   `json:"show"`  // by rarity
	Names   map[string]string `json:"names"` // what each rarity of it is called, like "rare rings"
	Looks   []KindLook        `json:"looks"` // to edit
	Any     bool              `json:"any"`   // shows something besides uniques
	ByLevel bool              `json:"byLevel"`
	Warning string            `json:"warning"`
}

// KindLook is a look that one rarity of a kind has.
type KindLook struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Rarity string `json:"rarity"`
}

// ChooseRequest shows or hides rarities of some kinds of item. No rarities means all but uniques.
type ChooseRequest struct {
	Settings starter.Settings `json:"settings"`
	Kinds    []string         `json:"kinds"`
	Rarities []string         `json:"rarities"`
	Show     bool             `json:"show"`
}

// StepRequest hides as much as one of the steps.
type StepRequest struct {
	Settings starter.Settings `json:"settings"`
	Step     string           `json:"step"`
}

// OutgrownRequest shows or hides flasks that are too weak by now.
type OutgrownRequest struct {
	Settings starter.Settings `json:"settings"`
	Show     bool             `json:"show"`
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
		Characters: starter.Characters, Weapons: starter.Weapons, OffHands: starter.OffHands, Accents: theme.Accents, Text: theme.TextKinds, Usual: starter.UsualTreatments(),
		Data: m.data.Version, Kinds: starter.Kinds, Levels: starter.Levels, Steps: starter.Steps,
		Start: starter.Settings{
			Name: "my-filter", Gear: []string{}, Defences: []string{}, Hide: starter.HideWhiteAndOffBuild,
			Icon: "Diamond", Theme: theme.Theme{Accent: theme.Accents[0].Color, Text: map[string]palette.Color{}},
			Changes: map[string]starter.Change{}, Items: map[string]string{},
			Kinds: map[string]starter.KindRule{},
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
	for _, id := range starter.Rarities {
		options.Rarities = append(options.Rarities, Rarity{Choice{id, starter.RarityNames[id]}, id != starter.Unique})
	}
	return options
}

// Preview runs typical drops through the filter that these settings give.
func (m Maker) Preview(s starter.Settings) (Preview, error) {
	text, err := starter.Text(s)
	if err != nil {
		return Preview{}, err
	}
	preview := Preview{Looks: looks(s), Warnings: s.Theme.Warnings(), Kinds: map[string]KindState{}, Beyond: beyond(s)}
	preview.Step = s.Step()
	preview.Summary, preview.Improved = summary(s, preview.Looks), improved(s)
	for _, kind := range starter.Kinds {
		preview.Kinds[kind.ID] = kindState(s, kind, preview.Looks)
		preview.UsesLevels = preview.UsesLevels || s.RuleFor(kind).HasLevels()
	}
	preview.Changed, preview.Treatments = s.ChangedItems(), map[string]string{}
	for _, items := range append(slices.Collect(maps.Values(s.GroupItems())), preview.Changed) {
		for _, name := range items {
			preview.Treatments[name] = s.Treatment(name)
		}
	}
	preview.Missing, preview.Problem = sentence(s.CheckBuild()), sentence(s.CheckComplete())
	file := filter.Parse(text)
	for _, sample := range starter.Samples(s, m.data) {
		drops, err := m.drops(s, file, sample, preview.Looks)
		if err != nil {
			return Preview{}, err
		}
		preview.Drops = append(preview.Drops, drops...)
	}
	return preview, nil
}

// sentence says an error to the player, or nothing if there is none.
func sentence(err error) string {
	if err == nil {
		return ""
	}
	return capital(err.Error()) + "."
}

func looks(s starter.Settings) map[string]Look {
	described, groups := map[string]Look{}, s.GroupItems()
	for id, values := range starter.Looks(s) {
		_, changed := s.Changes[id]
		described[id] = Look{starter.LookName(id), values, changed, lookWarnings(s, id, values), groups[id], shared(id)}
	}
	return described
}

// The darkest and lightest ground a label is likely to lie on.
var grounds = []palette.Color{{R: 60, G: 50, B: 35}, {R: 140, G: 115, B: 78}}

func lookWarnings(s starter.Settings, id string, look starter.Change) []string {
	if !*look.Show {
		item, _ := strings.CutPrefix(id, "item:")
		if id == starter.LookPlainMagic || id == starter.LookPlainWhite || starter.SharedLook(id) != "" || s.Items[item] == starter.TreatHide {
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

// editable is the look to change for a drop. Kinds that are not gear each have their own.
func editable(look, kind, rarity string) string {
	if own := starter.KindLook(kind, rarity); starter.SharedLook(own) != "" {
		return own
	}
	return look
}

func shared(look string) *Choice {
	if id := starter.SharedLook(look); id != "" {
		return &Choice{id, starter.LookName(id)}
	}
	return nil
}

func kindState(s starter.Settings, kind starter.Kind, looks map[string]Look) KindState {
	state := KindState{Show: map[string]bool{}, Names: map[string]string{}, Any: s.ShowsAny(kind), ByLevel: s.RuleFor(kind).HasLevels()}
	for _, rarity := range kind.Rarities {
		state.Show[rarity], state.Names[rarity] = s.Shows(kind, rarity), kind.Name(rarity)
		for _, id := range s.LooksOf(kind, rarity) {
			if look, ok := looks[id]; ok { // the build may have none yet
				state.Looks = append(state.Looks, KindLook{id, look.Title, rarity})
			}
		}
	}
	if rule := s.Kinds[kind.ID]; rule.Impossible() {
		state.Warning = fmt.Sprintf("Only uniques show: no area is both level %d or higher and level %d or lower.", rule.From, rule.To)
	}
	return state
}

// The levels of the page that show more than Basic does.
const (
	levelAdvanced = "advanced"
	levelExpert   = "expert"
)

// beyond is the simplest level of the page where the player can see everything they changed.
func beyond(s starter.Settings) string {
	if s.StepAndSwitches() { // both are choices in Basic
		if usual, err := s.WithStep(starter.StepRelaxed); err == nil {
			s = usual
		}
	}
	needs := ""
	if len(s.Theme.Text) > 0 || len(s.Changes) > 0 {
		needs = levelAdvanced
	}
	for _, kind := range starter.Kinds {
		rule := s.RuleFor(kind)
		if rule.HasLevels() {
			return levelExpert
		}
		// Basic can only turn a kind on or off, and has no switch for gear.
		if len(rule.Show) > 0 && (kind.Gear || s.ShowsAny(kind) || !s.Shows(kind, starter.Unique)) {
			needs = levelAdvanced
		}
	}
	if len(s.ChangedItems()) > 0 {
		return levelExpert
	}
	return needs
}

func summary(s starter.Settings, looks map[string]Look) string {
	var hidden []string
	for id, look := range looks {
		if *look.Values.Show || starter.OnlyInKinds(id) {
			continue
		}
		title := look.Title
		if !strings.HasPrefix(id, "item:") { // item names keep their capitals
			title = strings.ToLower(title[:1]) + title[1:]
		}
		if s.HidesOnlySome(id) {
			title = "most " + title
		}
		hidden = append(hidden, title)
	}
	slices.Sort(hidden)
	hidden = append(s.Hidden(), hidden...)
	if len(hidden) == 0 {
		return "Hides nothing."
	}
	return "Hides: " + strings.Join(hidden, "; ") + ". Shows everything else."
}

func improved(s starter.Settings) Improved {
	said := Improved{Text: s.Improved()}
	for _, id := range starter.ImprovedLooks {
		said.Looks = append(said.Looks, Choice{id, starter.LookName(id)})
	}
	return said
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

// Call runs a request by name. Its input is JSON: the settings, a text, or one of the Request types. The answer is JSON too:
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
	switch name {
	case "options":
		return m.Options(), nil
	case "restore":
		return m.Restore([]byte(input))
	case "search":
		return ask(input, func(text string) ([]Found, error) { return m.Search(text), nil })
	case "reopen":
		return ask(input, m.Reopen)
	case "check":
		return ask(input, m.Check)
	case "preview":
		return ask(input, m.Preview)
	case "choose":
		return ask(input, func(r ChooseRequest) (starter.Settings, error) { return r.Settings.Choose(r.Kinds, r.Rarities, r.Show) })
	case "step":
		return ask(input, func(r StepRequest) (starter.Settings, error) { return r.Settings.WithStep(r.Step) })
	case "outgrown":
		return ask(input, func(r OutgrownRequest) (starter.Settings, error) { return r.Settings.WithOutgrown(r.Show), nil })
	case "download":
		return ask(input, m.Download)
	}
	return nil, errors.New("unknown request " + name)
}

// ask reads the input and hands it to the function that answers.
func ask[Request, Answer any](input string, answer func(Request) (Answer, error)) (any, error) {
	var request Request
	if err := json.Unmarshal([]byte(input), &request); err != nil {
		return nil, fmt.Errorf("reading the request: %w", err)
	}
	return answer(request)
}

func capital(text string) string { return strings.ToUpper(text[:1]) + text[1:] }
