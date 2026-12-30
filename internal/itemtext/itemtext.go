// Package itemtext reads the text that the game copies when a player presses Ctrl+C on an item.
package itemtext

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Item is what the text says about an item.
type Item struct {
	Name       string      // as on its label, without the name that identifying it reveals
	Properties filter.Item // what a filter can ask about it
}

const (
	divider  = "--------"
	superior = "Superior "
)

var errNoItem = errors.New("this is not an item copied from the game in English: point at an item, press Ctrl+C, and paste all of it")

// Parse reads one copied item. The game has to be in English, because filters use English names.
func Parse(text string, data *gamedata.Data) (Item, error) {
	sections := split(text)
	rarity, names, ok := header(sections)
	if !ok {
		return Item{}, errNoItem
	}
	last := names[len(names)-1] // a rare or unique item has its own name above this
	base, ok := findBase(last, rarity, data)
	if !ok {
		return Item{}, fmt.Errorf("the game data has no item called %q", last)
	}
	item := Item{Name: base, Properties: filter.Item{"BaseType": base}}
	if strings.HasPrefix(last, superior) {
		item.Name = superior + base
	}
	if slices.Contains([]string{"Normal", "Magic", "Rare", "Unique"}, rarity) { // the text also has "Currency" and "Gem"
		item.Properties["Rarity"] = rarity
	}
	for _, section := range sections[1:] {
		for _, line := range section {
			readLine(line, item.Properties)
		}
	}
	return item, nil
}

// split gives the lines of every section, without empty ones.
func split(text string) [][]string {
	sections := [][]string{nil}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		switch {
		case line == divider:
			sections = append(sections, nil)
		case line != "":
			sections[len(sections)-1] = append(sections[len(sections)-1], line)
		}
	}
	return sections
}

// header finds the rarity and the lines with names.
func header(sections [][]string) (rarity string, names []string, ok bool) {
	for i, line := range sections[0] {
		if value, found := strings.CutPrefix(line, "Rarity: "); found {
			rarity, names = value, sections[0][i+1:]
		}
	}
	// A warning can stand between the rarity and the names, in a section of its own.
	if len(names) == 1 && strings.HasPrefix(names[0], "You cannot use this item") && len(sections) > 1 {
		names = sections[1]
	}
	return rarity, names, rarity != "" && len(names) > 0
}

// findBase finds the base type in the last line of the name.
func findBase(line, rarity string, data *gamedata.Data) (string, bool) {
	line = strings.TrimPrefix(line, superior)
	if renamed, ok := data.Renamed[line]; ok {
		line = renamed.To
	}
	if _, ok := data.Items[line]; ok {
		return line, true
	}
	if rarity != "Magic" {
		return "", false
	}
	// Modifiers surround the base type: "Stallion's Studded Boots of the Storm". The longest name that
	// fits is right, because some base types contain others.
	best := ""
	for _, name := range data.ItemNames {
		if len(name) > len(best) && strings.Contains(" "+line+" ", " "+name+" ") {
			best = name
		}
	}
	return best, best != ""
}

func readLine(line string, properties filter.Item) {
	switch line {
	case "Corrupted":
		properties["Corrupted"] = "True"
	case "Twice Corrupted":
		properties["Corrupted"], properties["TwiceCorrupted"] = "True", "True"
	case "Mirrored":
		properties["Mirrored"] = "True"
	}
	if rest, ok := strings.CutPrefix(line, "Unidentified"); ok && (rest == "" || strings.HasPrefix(rest, " (Tier ")) {
		properties["Identified"] = "False"
		setNumber(properties, "UnidentifiedItemTier", strings.TrimPrefix(rest, " (Tier "))
	}
	label, value, ok := strings.Cut(line, ": ")
	if !ok {
		return
	}
	switch label {
	case "Item Level":
		setNumber(properties, "ItemLevel", value)
	case "Quality":
		setNumber(properties, "Quality", strings.TrimPrefix(value, "+"))
	case "Stack Size":
		setNumber(properties, "StackSize", value)
	case "Waystone Tier":
		setNumber(properties, "WaystoneTier", value)
	case "Sockets":
		properties["Sockets"] = strconv.Itoa(len(strings.Fields(value)))
	}
}

// setNumber stores the number that the text starts with, if there is one: "1,260/10" is 1260.
func setNumber(properties filter.Item, property, text string) {
	text = strings.ReplaceAll(text, ",", "")
	end := strings.IndexFunc(text, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(text)
	}
	if n, err := strconv.Atoi(text[:end]); err == nil {
		properties[property] = strconv.Itoa(n)
	}
}
