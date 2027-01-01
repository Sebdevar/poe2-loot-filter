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
	Kind    string // whose rarity decides whether it shows, if any
	Group   string
	Caption string
	Item    filter.Item
}

// The other groups of samples.
const (
	groupSingle   = "Single items"
	groupCurrency = "Currency"
	groupMore     = "Other items"
)

// Samples has at least one drop for every look the filter can give, and for every rarity of every
// kind. Uniques that are not gear have one example for all. Items that the player treats
// differently are all there, with the look they have now.
func Samples(s Settings, data *gamedata.Data) []Sample {
	usual := usualItems{s, data}
	var samples []Sample
	add := func(sample Sample, base string, properties ...string) {
		if base == "" {
			return // nothing in the game fits, for example when every class is for the build
		}
		sample.Item = filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			sample.Item[properties[i]] = properties[i+1]
		}
		samples = append(samples, sample)
	}
	plain := func(group, look, caption, base string, properties ...string) {
		add(Sample{Look: look, Group: group, Caption: caption}, base, properties...)
	}
	// withLook shows the usual example of a look, then every item that the player gave it.
	withLook := func(group, look, caption, usual string) {
		plain(group, look, caption, usual)
		for _, name := range s.ChangedItems() {
			if name != usual && s.lookOf(name, "") == look {
				plain(group, look, caption, name)
			}
		}
	}
	ofKind := func(kind, look, caption, base, rarity string) {
		k, _ := kindByID(kind)
		add(Sample{Look: look, Kind: kind, Group: k.Group, Caption: caption}, base, "Rarity", rarity)
	}

	own, ownKind := "", KindWeapons
	for i, class := range s.Gear {
		base := usual.ofClass(class)
		if i == 0 {
			own = base
		}
		if i == len(s.Gear)-1 {
			ofKind(KindWeapons, LookUniqueBuild, "Unique", base, Unique)
		}
	}
	for _, class := range s.Gear[:min(3, len(s.Gear))] {
		caption := "Rare weapon"
		if slices.Contains(OffHands, class) {
			caption = "Rare off-hand"
		}
		ofKind(KindWeapons, LookRareWeapon, caption, usual.ofClass(class), Rare)
	}
	for i, defence := range s.Defences[:min(2, len(s.Defences))] {
		caption := []string{"Rare armour, your goal", "Rare armour, also fine"}[i]
		look := []string{LookRareGoal, LookRareFine}[i]
		ofKind(KindArmour, look, caption, usual.boots(defence), Rare)
	}
	if own == "" && len(s.Defences) > 0 {
		own, ownKind = usual.boots(s.Defences[0]), KindArmour
		ofKind(KindArmour, LookUniqueBuild, "Unique", own, Unique)
	}
	weapons, _ := kindByID(KindWeapons)
	limits := s.RuleFor(weapons).Magic
	if len(limits) == 0 || ownKind != KindWeapons {
		ofKind(ownKind, LookMagicBuild, "Magic gear", own, Magic)
	} else if len(limits) < len(s.Gear) {
		free := slices.IndexFunc(s.Gear, func(class string) bool { return limits[class] == 0 })
		ofKind(KindWeapons, LookMagicBuild, "Magic gear", usual.ofClass(s.Gear[free]), Magic)
	}
	for _, class := range s.Gear {
		if limits[class] > 0 {
			ofKind(KindWeapons, LookMagicBuild, "Magic "+strings.ToLower(class), usual.ofClass(class), Magic)
		}
	}
	if ownKind == KindWeapons && len(s.Defences) > 0 {
		ofKind(KindArmour, LookMagicBuild, "Magic armour", usual.boots(s.Defences[0]), Magic)
	}

	for _, name := range s.ChangedItems() {
		if s.hasRule(name) {
			plain(groupSingle, ItemLook(name), classOf(data, name), name)
		}
	}
	groups := s.GroupItems()
	withLook(groupCurrency, LookJackpot, "Jackpot", prefer("Divine Orb", groups[LookJackpot]))
	withLook(groupCurrency, LookValuable, "Valuable", prefer("Chaos Orb", groups[LookValuable]))
	withLook(groupCurrency, LookCrafting, "For crafting", prefer("Exalted Orb", groups[LookCrafting]))

	for _, kind := range Kinds {
		if kind.Gear {
			continue
		}
		for i, rarity := range kind.Rarities {
			if rarity == Unique {
				continue
			}
			look := SharedLook(KindLook(kind.ID, rarity))
			if _, restyled := s.Changes[KindLook(kind.ID, rarity)]; restyled || s.differs(kind, rarity) {
				look = KindLook(kind.ID, rarity)
			}
			name := kind.Name(rarity)
			ofKind(kind.ID, look, strings.ToUpper(name[:1])+name[1:], usual.ofKind(kind, i), rarity)
		}
	}

	other := usual.offBuild()
	ofKind(KindOtherGear, LookUnique, "Unique gear for other builds", other, Unique)
	ofKind(KindOtherGear, LookRare, "Rare gear for other builds", other, Rare)
	ofKind(KindOtherGear, LookPlainMagic, "Magic gear for other builds", other, Magic)

	plain(groupMore, LookGem, "Uncut gem", usual.like("Uncut Skill Gem (Level 9)"))
	plain(groupMore, LookQuest, "Quest item", usual.like("Final Letter"))
	plain(groupMore, LookMagicUseful, "Magic, with sockets or quality", other, "Rarity", Magic, "Quality", "5")
	white, whiteKind := own, ownKind
	if white == "" {
		white, whiteKind = other, KindOtherGear
	}
	plain(groupMore, LookWhiteUseful, "White, with sockets or quality", white, "Rarity", Normal, "Quality", "5")
	withLook(groupMore, LookOther, "Everything else", usual.like("Scroll of Wisdom", "Adept Rune"))
	if gold := "Gold"; s.lookOf(gold, "") == "" { // players look for it
		plain(groupMore, LookOther, "Everything else", gold)
	}
	if whiteKind != KindOtherGear {
		ofKind(whiteKind, LookPlainWhite, "White gear for your build", white, Normal)
	}
	if other != "" {
		ofKind(KindOtherGear, LookPlainWhite, "White gear for other builds", other, Normal)
	}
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

// examples are well known base types, one for each rarity.
var examples = map[string][]string{
	"Rings":   {"Iron Ring", "Amethyst Ring", "Sapphire Ring"},
	"Amulets": {"Crimson Amulet", "Amber Amulet", "Azure Amulet"},
	"Belts":   {"Rawhide Belt", "Linen Belt", "Wide Belt"},
	"Jewels":  {"Ruby", "Emerald"},
	"Charms":  {"Ruby Charm", "Stone Charm"},
}

// ofKind picks a different example for each rarity: of flasks a weak and a strong one.
func (u usualItems) ofKind(kind Kind, i int) string {
	if kind.Outgrows {
		size := flaskSizes[min(i, 1)*(len(flaskSizes)-1)].name
		return u.like(size + " " + strings.TrimSuffix(kind.ID, "s"))
	}
	return u.like(examples[kind.ID][i])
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
