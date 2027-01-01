// Package gamedata loads the snapshots in data/.
package gamedata

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// Item is what a filter can know about a base type.
type Item struct {
	Classes      []string `json:"classes"` // the first one is the class that drops
	DropLevel    int      `json:"drop_level"`
	Width        int      `json:"w"`
	Height       int      `json:"h"`
	Armour       int      `json:"armour,omitempty"`
	Evasion      int      `json:"evasion,omitempty"`
	EnergyShield int      `json:"energy_shield,omitempty"`
	Ward         int      `json:"ward,omitempty"`
}

// ValueType says which values a keyword accepts.
type ValueType string

// Value types of conditions.
const (
	Number    ValueType = "number"
	Bool      ValueType = "bool"
	Rarity    ValueType = "rarity"
	Influence ValueType = "influence"
	Sockets   ValueType = "sockets"
	Mods      ValueType = "mods"
	Class     ValueType = "class"
	BaseType  ValueType = "basetype"
	Text      ValueType = "text"
)

// Value types of actions.
const (
	Flag  ValueType = "flag"
	Font  ValueType = "font"
	Color ValueType = "color"
	Sound ValueType = "sound"
	File  ValueType = "file"
	Icon  ValueType = "icon"
	Beam  ValueType = "beam"
)

// Unconfirmed marks a condition nobody has seen working in Path of Exile 2.
const Unconfirmed = "unconfirmed"

// Keyword describes one condition or action.
type Keyword struct {
	Type ValueType `json:"type"`
	PoE2 string    `json:"poe2"`
}

// Syntax is the official syntax page as data.
type Syntax struct {
	Source     string             `json:"source"`
	PageSHA    string             `json:"page_sha"`
	Blocks     []string           `json:"blocks"`
	Conditions map[string]Keyword `json:"conditions"`
	Actions    map[string]Keyword `json:"actions"`
}

// Rename is an announced change of an item's name.
type Rename struct {
	To    string
	Patch string
}

// Data is everything known about the game.
type Data struct {
	Version   string
	Syntax    Syntax
	Items     map[string]Item
	ItemNames []string // sorted
	Classes   []string // sorted
	Mods      []string // sorted
	Renamed   map[string]Rename
	Removed   map[string]string // item name to patch
	Extra     map[string]bool   // names the game accepts but the export lacks
}

// Load reads the snapshots from a folder, on disk or embedded.
func Load(files fs.FS) (*Data, error) {
	d := &Data{Renamed: map[string]Rename{}, Removed: map[string]string{}, Extra: map[string]bool{}}
	var game struct {
		Version string `json:"version"`
	}
	var overrides struct {
		ExtraBaseTypes []string `json:"extra_base_types"`
	}
	for name, target := range map[string]any{
		"game.json": &game, "overrides.json": &overrides, "syntax.json": &d.Syntax,
		"items.json": &d.Items, "classes.json": &d.Classes, "mods.json": &d.Mods,
	} {
		if err := readJSON(files, name, target); err != nil {
			return nil, err
		}
	}
	d.Version = game.Version
	for _, name := range overrides.ExtraBaseTypes {
		d.Extra[name] = true
	}
	d.ItemNames = slices.Sorted(maps.Keys(d.Items))
	return d, d.loadPatches(files)
}

func (d *Data) loadPatches(files fs.FS) error {
	names, err := fs.Glob(files, "patches/*.json") // in name order
	if err != nil {
		return err
	}
	for _, name := range names {
		var patch struct {
			Patch   string            `json:"patch"`
			Renamed map[string]string `json:"renamed"`
			Removed []string          `json:"removed"`
		}
		if err := readJSON(files, name, &patch); err != nil {
			return err
		}
		for from, to := range patch.Renamed {
			d.Renamed[from] = Rename{To: to, Patch: patch.Patch}
		}
		for _, item := range patch.Removed {
			d.Removed[item] = patch.Patch
		}
	}
	return nil
}

func readJSON(files fs.FS, name string, target any) error {
	raw, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Find lists the base types whose name or class contains the text, in any case.
// The closest names come first: the text itself, then those that start with it.
func (d *Data) Find(text string) []string {
	text = strings.ToLower(text)
	var found []string
	for _, name := range d.ItemNames {
		if strings.Contains(strings.ToLower(name), text) ||
			strings.Contains(strings.ToLower(strings.Join(d.Items[name].Classes, ", ")), text) {
			found = append(found, name)
		}
	}
	slices.SortStableFunc(found, func(a, b string) int { return distance(a, text) - distance(b, text) })
	return found
}

// distance is lower for names that are more likely meant by the text, which is in lower case.
func distance(name, text string) int {
	switch name = strings.ToLower(name); {
	case name == text:
		return 0
	case strings.HasPrefix(name, text):
		return 1
	}
	return 2
}
