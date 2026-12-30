// Package gamedata loads and refreshes the snapshots in data/.
package gamedata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// Load reads the snapshots from dir.
func Load(dir string) (*Data, error) {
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
		if err := readJSON(filepath.Join(dir, name), target); err != nil {
			return nil, err
		}
	}
	d.Version = game.Version
	for _, name := range overrides.ExtraBaseTypes {
		d.Extra[name] = true
	}
	d.ItemNames = sortedKeys(d.Items)
	return d, d.loadPatches(filepath.Join(dir, "patches"))
}

func (d *Data) loadPatches(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	slices.Sort(files)
	for _, file := range files {
		var patch struct {
			Patch   string            `json:"patch"`
			Renamed map[string]string `json:"renamed"`
			Removed []string          `json:"removed"`
		}
		if err := readJSON(file, &patch); err != nil {
			return err
		}
		for from, to := range patch.Renamed {
			d.Renamed[from] = Rename{To: to, Patch: patch.Patch}
		}
		for _, name := range patch.Removed {
			d.Removed[name] = patch.Patch
		}
	}
	return nil
}

func readJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
