package starter

import (
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Sample is a typical drop, to show what a filter does.
type Sample struct {
	Group   string
	Caption string
	Item    filter.Item
}

// Samples has at least one drop for every look the filter can give.
func Samples(s Settings, data *gamedata.Data) []Sample {
	var samples []Sample
	add := func(group, caption, base string, properties ...string) {
		if base == "" {
			return // nothing in the game fits, for example when every class is for the build
		}
		item := filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i]] = properties[i+1]
		}
		samples = append(samples, Sample{group, caption, item})
	}
	const build, currency, always, less = "For your build", "Currency", "Always worth a look", "Less important"

	var own string
	for i, class := range s.Gear {
		base := firstOfClass(data, class)
		if i == 0 {
			own = base
		}
		if i == len(s.Gear)-1 {
			add(build, "Unique", base, "Rarity", "Unique")
		}
	}
	for _, class := range s.Gear[:min(3, len(s.Gear))] {
		caption := "Rare weapon"
		if slices.Contains(OffHands, class) {
			caption = "Rare off-hand"
		}
		add(build, caption, firstOfClass(data, class), "Rarity", "Rare")
	}
	for i, defence := range s.Defences[:min(2, len(s.Defences))] {
		caption := []string{"Rare armour, your goal", "Rare armour, also fine"}[i]
		add(build, caption, firstArmour(data, "Boots", defence), "Rarity", "Rare")
	}
	if own == "" && len(s.Defences) > 0 {
		own = firstArmour(data, "Boots", s.Defences[0])
		add(build, "Unique", own, "Rarity", "Unique")
	}
	add(build, "Magic gear", own, "Rarity", "Magic")

	add(currency, "Jackpot", "Divine Orb")
	add(currency, "Valuable", "Chaos Orb")
	add(currency, "For crafting", "Exalted Orb")

	other := offBuild(s, data)
	add(always, "Unique for other builds", other, "Rarity", "Unique")
	add(always, "Rare jewellery", "Sapphire Ring", "Rarity", "Rare")
	add(always, "Uncut gem", "Uncut Skill Gem (Level 9)")
	add(always, "Quest item", "Final Letter")

	add(less, "Rare for other builds", other, "Rarity", "Rare")
	add(less, "Magic flask or jewellery", firstOfClass(data, "Life Flasks"), "Rarity", "Magic")
	plain := own
	if plain == "" {
		plain = other
	}
	add(less, "White, with sockets or quality", plain, "Rarity", "Normal", "Quality", "5")
	add(less, "Everything else", "Scroll of Wisdom")
	add(less, "Magic, for other builds", other, "Rarity", "Magic")
	add(less, "White gear", plain, "Rarity", "Normal")
	return samples
}

// offBuild is a base type the build has no use for, or empty if it uses everything.
func offBuild(s Settings, data *gamedata.Data) string {
	for _, class := range slices.Concat(Weapons, OffHands) {
		if !slices.Contains(s.Gear, class) {
			return firstOfClass(data, class)
		}
	}
	for _, defence := range Defences {
		if !slices.Contains(s.Defences, defence) {
			return firstArmour(data, "Boots", defence)
		}
	}
	return ""
}

func firstOfClass(data *gamedata.Data, class string) string {
	return first(data, func(item gamedata.Item) bool { return item.Classes[0] == class })
}

func firstArmour(data *gamedata.Data, class, wanted string) string {
	return first(data, func(item gamedata.Item) bool { return item.Classes[0] == class && defence(item) == wanted })
}

// first finds a base type that still drops, or returns nothing.
func first(data *gamedata.Data, match func(gamedata.Item) bool) string {
	for _, name := range data.ItemNames {
		if _, removed := data.Removed[name]; !removed && match(data.Items[name]) {
			return name
		}
	}
	return ""
}

func defence(item gamedata.Item) string {
	var has []string
	for _, d := range []struct {
		name  string
		value int
	}{{"armour", item.Armour}, {"evasion", item.Evasion}, {"energy-shield", item.EnergyShield}} {
		if d.value > 0 {
			has = append(has, d.name)
		}
	}
	return strings.Join(has, "+")
}
