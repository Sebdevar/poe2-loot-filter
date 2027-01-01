package maker

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/itemtext"
	"github.com/Sebdevar/poe2-loot-filter/internal/look"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

// CheckRequest is an item copied from the game, and the settings of the filter to try it on.
type CheckRequest struct {
	Settings  starter.Settings `json:"settings"`
	Text      string           `json:"text"`
	AreaLevel int              `json:"areaLevel"` // an item does not say where it dropped
}

// Checked is what the filter does with one real item.
type Checked struct {
	Drop  Drop   `json:"drop"`
	Rule  string `json:"rule"`  // the rule that decided, in words
	Facts string `json:"facts"` // what was read from the item, so the player can spot a mistake
	Note  string `json:"note"`  // what the answer takes for granted, if that matters
	Item  string `json:"item"`  // the base type, for treating it differently; empty if a rule cannot name it
}

// Check runs an item copied from the game through the filter that these settings give.
func (m Maker) Check(request CheckRequest) (Checked, error) {
	item, err := itemtext.Parse(request.Text, m.data)
	if err != nil {
		return Checked{}, err
	}
	text, err := starter.Text(request.Settings)
	if err != nil {
		return Checked{}, err
	}
	file := filter.Parse(text)
	item.Properties["AreaLevel"] = strconv.Itoa(request.AreaLevel)
	got, err := file.Explain(item.Properties, m.data)
	if err != nil {
		return Checked{}, err
	}
	decider, _ := got.Decider() // the last rule matches everything, so there always is one
	at := slices.IndexFunc(file.Blocks, func(b filter.Block) bool { return b.Line == decider.Line })
	if at < 0 {
		return Checked{}, fmt.Errorf("no rule decides about %s", item.Name)
	}
	note, err := m.note(request.Settings, file, item.Properties)
	if err != nil {
		return Checked{}, err
	}
	base := item.Properties["BaseType"]
	class := m.data.Items[base].Classes[0]
	rarity := item.Properties["Rarity"]
	id, kind := request.Settings.Decides(starter.BlockLooks(request.Settings)[at], m.data.Items[base], rarity)
	checked := Checked{
		Drop: Drop{
			Look: editable(id, kind, rarity), Kind: kind, Rarity: rarity, Name: item.Name, Caption: class,
			Hidden: got.Result() == "Hide", Label: look.Of(got.Styles, item.Properties["Rarity"], class),
		},
		Rule: capital(decider.Comment), Facts: facts(item.Properties, class), Note: note,
	}
	if _, removed := m.data.Removed[base]; !removed && starter.ValidItemName(base) {
		checked.Item = base
	}
	return checked, nil
}

// note says which levels the answer takes for granted, if another level could change it.
func (m Maker) note(s starter.Settings, file filter.File, item filter.Item) (string, error) {
	kind, _ := s.KindOf(m.data.Items[item["BaseType"]])
	steps := s.RuleFor(kind).Steps()
	type assumption struct{ property, words string }
	assumptions := []assumption{{"AreaLevel", fmt.Sprintf("This answer is for an area of level %s.", item["AreaLevel"])}}
	if item["ItemLevel"] == "" {
		assumptions = append(assumptions, assumption{"ItemLevel", "The text does not say the item level, so this answer may be wrong."})
	}
	var said []string
	for _, assumed := range assumptions {
		matters, err := m.matters(file, item, assumed.property, steps)
		if err != nil {
			return "", err
		}
		if matters {
			said = append(said, assumed.words)
		}
	}
	return strings.Join(said, " "), nil
}

// matters asks the filter itself whether another level would let another rule decide. The player's rule
// for the kind cannot tell: levels never hide a unique, and a single item's own rule comes first.
func (m Maker) matters(file filter.File, item filter.Item, property string, steps []int) (bool, error) {
	usual, err := file.Explain(item, m.data)
	if err != nil {
		return false, err
	}
	decider, _ := usual.Decider()
	placed := maps.Clone(item)
	for _, level := range steps {
		placed[property] = strconv.Itoa(level)
		got, err := file.Explain(placed, m.data)
		if err != nil {
			return false, err
		}
		if other, _ := got.Decider(); other.Line != decider.Line {
			return true, nil
		}
	}
	return false, nil
}

func facts(item filter.Item, class string) string {
	said := []string{class}
	add := func(property, format string) {
		if value := item[property]; value != "" && value != "0" {
			said = append(said, fmt.Sprintf(format, value))
		}
	}
	if rarity := item["Rarity"]; rarity != "" {
		said = append(said, strings.ToLower(rarity))
	}
	add("ItemLevel", "item level %s")
	add("Quality", "%s%% quality")
	add("Sockets", "sockets: %s")
	add("StackSize", "stack of %s")
	if item["Identified"] == "False" {
		said = append(said, "unidentified")
	}
	if item["Corrupted"] == "True" {
		said = append(said, "corrupted")
	}
	return strings.Join(said, ", ") + "."
}
