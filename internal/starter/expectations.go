package starter

import (
	"slices"

	"github.com/Sebdevar/poe2-loot-filter/internal/expect"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Expectations lists drops whose outcome must not change by accident. Each one names
// the look it should have, so a look that the player hides is expected to be hidden.
func Expectations(s Settings, data *gamedata.Data) []expect.Case {
	var cases []expect.Case
	example := usualItems{data: data} // even if treated specially: that is worth checking too
	add := func(look, base string, properties ...string) {
		item := filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i]] = properties[i+1]
		}
		outcome := expect.Show
		if s.hides(s.lookOf(base, look)) {
			outcome = expect.Hide
		}
		cases = append(cases, expect.Case{Item: item, Expect: outcome})
	}
	add(LookJackpot, "Divine Orb")
	add(LookValuable, "Chaos Orb")
	add(LookCrafting, "Exalted Orb")
	for _, gem := range []string{"Uncut Skill Gem (Level 9)", "Uncut Support Gem (Level 3)", "Uncut Spirit Gem (Level 9)"} {
		add(LookGem, gem)
	}
	for _, base := range []string{"Scroll of Wisdom", "Gold", "Ruby", "Adept Rune", "Amethyst Charm"} {
		add(LookOther, base)
	}
	add(LookOther, "Amethyst Ring", "Rarity", "Normal")

	gear := func(base, unique, rare, magic string) {
		if base == "" {
			return
		}
		usefulMagic := LookMagicUseful
		if magic == LookMagicBuild {
			usefulMagic = magic
		}
		add(LookPlainWhite, base, "Rarity", "Normal")
		add(LookWhiteUseful, base, "Rarity", "Normal", "Sockets", "1")
		add(LookWhiteUseful, base, "Rarity", "Normal", "Quality", "5")
		add(magic, base, "Rarity", "Magic")
		add(usefulMagic, base, "Rarity", "Magic", "Quality", "5")
		add(rare, base, "Rarity", "Rare")
		add(unique, base, "Rarity", "Unique")
	}
	for _, name := range s.ChangedItems() {
		add(LookOther, name)
	}
	for _, class := range GearClasses {
		if slices.Contains(s.Gear, class) {
			gear(example.ofClass(class), LookUniqueBuild, LookRareWeapon, LookMagicBuild)
		} else {
			gear(example.ofClass(class), LookUnique, LookRare, LookPlainMagic)
		}
	}
	for _, d := range Defences {
		base := example.boots(d)
		switch slices.Index(s.Defences, d) {
		case -1:
			gear(base, LookUnique, LookRare, LookPlainMagic)
		case 0:
			gear(base, LookUniqueBuild, LookRareGoal, LookMagicBuild)
		default:
			gear(base, LookUniqueBuild, LookRareFine, LookMagicBuild)
		}
	}
	return cases
}
