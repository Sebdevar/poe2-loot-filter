package itemtext

import (
	"maps"
	"strings"
	"testing"

	files "github.com/Sebdevar/poe2-loot-filter/data"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

func load(t *testing.T) *gamedata.Data {
	t.Helper()
	data, err := gamedata.Load(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// lines writes a copied item; "-" stands for the divider.
func lines(parts ...string) string {
	return strings.ReplaceAll(strings.Join(parts, "\r\n"), "\n-", "\n"+divider)
}

func TestParse(t *testing.T) {
	data := load(t)
	for name, test := range map[string]struct {
		text, name string
		want       filter.Item
	}{
		"rare": {
			lines("Item Class: Bows", "Rarity: Rare", "Test Name", "Obliterator Bow", "-", "Quality: +25% (augmented)",
				"Attacks per Second: 1.15", "-", "Requires: Level 78, 163 (unmet) Dex", "-", "Sockets: S S ", "-", "Item Level: 81",
				"-", `{ Prefix Modifier "Flaring" (Tier: 1) }`, "Adds 32(26-39) to 59(44-66) Physical Damage", "-", "Corrupted"),
			"Obliterator Bow",
			filter.Item{"Rarity": "Rare", "Quality": "25", "Sockets": "2", "ItemLevel": "81", "Corrupted": "True"},
		},
		"magic": {
			lines("Item Class: Boots", "Rarity: Magic", "Stallion's Studded Boots of the Storm", "-", "Item Level: 40"),
			"Studded Boots", filter.Item{"Rarity": "Magic", "ItemLevel": "40"},
		},
		"magic with a base inside another": {
			lines("Rarity: Magic", "Sturdy Runeforged Aegis Buckler of Tests", "-", "Item Level: 40"),
			"Runeforged Aegis Buckler", filter.Item{"Rarity": "Magic", "ItemLevel": "40"},
		},
		"unidentified": {
			lines("Item Class: Rings", "Rarity: Magic", "Sapphire Ring", "-", "Item Level: 54", "-", "Unidentified (Tier 4)"),
			"Sapphire Ring",
			filter.Item{"Rarity": "Magic", "ItemLevel": "54", "Identified": "False", "UnidentifiedItemTier": "4"},
		},
		"superior": {
			lines("Item Class: Wands", "Rarity: Rare", "Superior Volatile Wand", "-", "Quality: +9%", "-", "Unidentified"),
			"Superior Volatile Wand", filter.Item{"Rarity": "Rare", "Quality": "9", "Identified": "False"},
		},
		"stack": {
			lines("Item Class: Stackable Currency", "Rarity: Currency", "Divine Orb", "-", "Stack Size: 1,260/10"),
			"Divine Orb", filter.Item{"StackSize": "1260"},
		},
		"waystone": {
			lines("Item Class: Waystones", "Rarity: Normal", "Waystone (Tier 15)", "-", "Waystone Tier: 15"),
			"Waystone (Tier 15)", filter.Item{"Rarity": "Normal", "WaystoneTier": "15"},
		},
		"cannot use": {
			lines("Item Class: Rings", "Rarity: Rare", "You cannot use this item. Its stats will be ignored", "-",
				"Test Name", "Sapphire Ring", "-", "Item Level: 9"),
			"Sapphire Ring", filter.Item{"Rarity": "Rare", "ItemLevel": "9"},
		},
	} {
		got, err := Parse(test.text, data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		test.want["BaseType"] = strings.TrimPrefix(test.name, superior)
		if got.Name != test.name || !maps.Equal(got.Properties, test.want) {
			t.Errorf("%s: got %+v, want %s %v", name, got, test.name, test.want)
		}
	}
}

func TestParseRefusesOtherText(t *testing.T) {
	data := load(t)
	for _, text := range []string{
		"", divider, "hello", "Rarity: Rare", lines("Rarity: Rare", "-"), lines("Rarity: Rare", "Test Name", "Mud Hat"),
		lines("Rarity: Magic", "Mud Hat of Tests"), lines("Gegenstandsklasse: Ringe", "Seltenheit: Selten", "Sapphire Ring"),
	} {
		if got, err := Parse(text, data); err == nil {
			t.Errorf("%q: got %+v", text, got)
		}
	}
}
