package starter

import (
	"slices"

	"github.com/Sebdevar/poe2-loot-filter/internal/expect"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Expectations lists drops whose outcome must not change by accident.
func Expectations(s Settings, data *gamedata.Data) []expect.Case {
	var cases []expect.Case
	add := func(outcome, base string, properties ...string) {
		item := filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i]] = properties[i+1]
		}
		cases = append(cases, expect.Case{Item: item, Expect: outcome})
	}
	for _, base := range []string{
		"Divine Orb", "Chaos Orb", "Exalted Orb", "Scroll of Wisdom", "Gold", "Uncut Skill Gem (Level 9)",
		"Uncut Support Gem (Level 3)", "Uncut Spirit Gem (Level 9)", "Ruby", "Adept Rune", "Amethyst Charm",
	} {
		add(expect.Show, base)
	}
	add(expect.Show, "Amethyst Ring", "Rarity", "Normal")

	white, offBuildMagic := expect.Show, expect.Show
	if s.Hide != HideNothing {
		white = expect.Hide
	}
	if s.Hide == HideWhiteAndOffBuild {
		offBuildMagic = expect.Hide
	}
	gear := func(base string, build bool) {
		if base == "" {
			return
		}
		magic := expect.Show
		if !build {
			magic = offBuildMagic
		}
		add(white, base, "Rarity", "Normal")
		add(expect.Show, base, "Rarity", "Normal", "Sockets", "1")
		add(expect.Show, base, "Rarity", "Normal", "Quality", "5")
		add(magic, base, "Rarity", "Magic")
		add(expect.Show, base, "Rarity", "Magic", "Quality", "5")
		add(expect.Show, base, "Rarity", "Rare")
		add(expect.Show, base, "Rarity", "Unique")
	}
	for _, class := range GearClasses {
		gear(firstOfClass(data, class), slices.Contains(s.Gear, class))
	}
	for _, d := range Defences {
		gear(firstArmour(data, "Boots", d), slices.Contains(s.Defences, d))
	}
	return cases
}
