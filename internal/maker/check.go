package maker

import (
	"fmt"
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
	base := item.Properties["BaseType"]
	class := m.data.Items[base].Classes[0]
	rarity := item.Properties["Rarity"]
	id, kind := request.Settings.Decides(starter.BlockLooks(request.Settings)[at], m.data.Items[base], rarity)
	checked := Checked{
		Drop: Drop{
			Look: editable(id, kind, rarity), Kind: kind, Rarity: rarity, Name: item.Name, Caption: class,
			Hidden: got.Result() == "Hide", Label: look.Of(got.Styles, item.Properties["Rarity"], class),
		},
		Rule: capital(decider.Comment), Facts: facts(item.Properties, class),
	}
	if _, removed := m.data.Removed[base]; !removed && starter.ValidItemName(base) {
		checked.Item = base
	}
	return checked, nil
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
