package starter

import (
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Sample is a typical drop, to show what a filter does.
type Sample struct {
	Look    string // which look it has, unless a rule is wrong
	Group   string
	Caption string
	Item    filter.Item
}

// Samples has at least one drop for every look the filter can give.
func Samples(s Settings, data *gamedata.Data) []Sample {
	usual := usualItems{s, data}
	var samples []Sample
	add := func(look, group, caption, base string, properties ...string) {
		if base == "" {
			return // nothing in the game fits, for example when every class is for the build
		}
		item := filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i]] = properties[i+1]
		}
		samples = append(samples, Sample{look, group, caption, item})
	}
	const build, single, currency, always, less = "For your build", "Single items", "Currency", "Always worth a look", "Less important"

	var own string
	for i, class := range s.Gear {
		base := usual.ofClass(class)
		if i == 0 {
			own = base
		}
		if i == len(s.Gear)-1 {
			add(LookUniqueBuild, build, "Unique", base, "Rarity", "Unique")
		}
	}
	for _, class := range s.Gear[:min(3, len(s.Gear))] {
		caption := "Rare weapon"
		if slices.Contains(OffHands, class) {
			caption = "Rare off-hand"
		}
		add(LookRareWeapon, build, caption, usual.ofClass(class), "Rarity", "Rare")
	}
	for i, defence := range s.Defences[:min(2, len(s.Defences))] {
		caption := []string{"Rare armour, your goal", "Rare armour, also fine"}[i]
		look := []string{LookRareGoal, LookRareFine}[i]
		add(look, build, caption, usual.boots(defence), "Rarity", "Rare")
	}
	if own == "" && len(s.Defences) > 0 {
		own = usual.boots(s.Defences[0])
		add(LookUniqueBuild, build, "Unique", own, "Rarity", "Unique")
	}
	add(LookMagicBuild, build, "Magic gear", own, "Rarity", "Magic")

	for _, name := range s.ChangedItems() {
		if s.hasRule(name) {
			add(ItemLook(name), single, classOf(data, name), name)
		}
	}
	groups := s.GroupItems()
	add(LookJackpot, currency, "Jackpot", prefer("Divine Orb", groups[LookJackpot]))
	add(LookValuable, currency, "Valuable", prefer("Chaos Orb", groups[LookValuable]))
	add(LookCrafting, currency, "For crafting", prefer("Exalted Orb", groups[LookCrafting]))

	other := usual.offBuild()
	add(LookUnique, always, "Unique for other builds", other, "Rarity", "Unique")
	add(LookRareJewellery, always, "Rare jewellery", usual.like("Sapphire Ring"), "Rarity", "Rare")
	add(LookGem, always, "Uncut gem", usual.like("Uncut Skill Gem (Level 9)"))
	add(LookQuest, always, "Quest item", usual.like("Final Letter"))

	add(LookRare, less, "Rare for other builds", other, "Rarity", "Rare")
	add(LookMagic, less, "Magic flask or jewellery", usual.ofClass("Life Flasks"), "Rarity", "Magic")
	add(LookMagicUseful, less, "Magic, with sockets or quality", other, "Rarity", "Magic", "Quality", "5")
	plain := own
	if plain == "" {
		plain = other
	}
	add(LookWhiteUseful, less, "White, with sockets or quality", plain, "Rarity", "Normal", "Quality", "5")
	add(LookOther, less, "Everything else", usual.like("Scroll of Wisdom", "Gold", "Adept Rune"))
	add(LookPlainMagic, less, "Magic, for other builds", other, "Rarity", "Magic")
	add(LookPlainWhite, less, "White gear", plain, "Rarity", "Normal")
	return samples
}

// usualItems finds examples that have no special treatment, so they show the rule for their kind.
type usualItems struct {
	s    Settings
	data *gamedata.Data
}

func (u usualItems) first(match func(gamedata.Item) bool) string {
	for _, name := range u.data.ItemNames {
		if _, removed := u.data.Removed[name]; !removed && u.s.lookOf(name, "") == "" && match(u.data.Items[name]) {
			return name
		}
	}
	return ""
}

func (u usualItems) ofClass(class string) string {
	return u.first(func(item gamedata.Item) bool { return item.Classes[0] == class })
}

func (u usualItems) boots(wanted string) string {
	return u.first(func(item gamedata.Item) bool { return item.Classes[0] == "Boots" && defence(item) == wanted })
}

// like is the first of these items without a special treatment, or else another one of the same class.
func (u usualItems) like(names ...string) string {
	for _, name := range names {
		if u.s.lookOf(name, "") == "" {
			return name
		}
	}
	return u.ofClass(classOf(u.data, names[0]))
}

// offBuild is a base type the build has no use for, or empty if it uses everything.
func (u usualItems) offBuild() string {
	for _, class := range slices.Concat(Weapons, OffHands) {
		if !slices.Contains(u.s.Gear, class) {
			return u.ofClass(class)
		}
	}
	for _, defence := range Defences {
		if !slices.Contains(u.s.Defences, defence) {
			return u.boots(defence)
		}
	}
	return ""
}

func classOf(data *gamedata.Data, name string) string {
	if classes := data.Items[name].Classes; len(classes) > 0 {
		return classes[0]
	}
	return ""
}

// prefer picks a well known item if the group has it, or else its first one.
func prefer(name string, group []string) string {
	switch {
	case slices.Contains(group, name):
		return name
	case len(group) > 0:
		return group[0]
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
