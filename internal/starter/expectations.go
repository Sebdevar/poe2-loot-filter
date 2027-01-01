package starter

import (
	"slices"
	"strconv"

	"github.com/Sebdevar/poe2-loot-filter/internal/expect"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Expectations lists drops whose outcome must not change by accident. They follow from the
// settings, not from the rules, so a mistake in the rules shows.
func Expectations(s Settings, data *gamedata.Data) []expect.Case {
	var cases []expect.Case
	example := usualItems{data: data} // even if treated specially: that is worth checking too
	add := func(shown bool, base string, properties ...string) {
		if base == "" {
			return
		}
		item := filter.Item{"BaseType": base}
		for i := 0; i < len(properties); i += 2 {
			item[properties[i]] = properties[i+1]
		}
		outcome := expect.Show
		if !shown {
			outcome = expect.Hide
		}
		cases = append(cases, expect.Case{Item: item, Expect: outcome})
	}
	// byLook is for drops that only their look decides about.
	byLook := func(look, base string) { add(!s.hides(s.lookOf(base, look)), base) }

	byLook(LookJackpot, "Divine Orb")
	byLook(LookValuable, "Chaos Orb")
	byLook(LookCrafting, "Exalted Orb")
	for _, gem := range []string{"Uncut Skill Gem (Level 9)", "Uncut Support Gem (Level 3)", "Uncut Spirit Gem (Level 9)"} {
		byLook(LookGem, gem)
	}
	for _, base := range []string{"Scroll of Wisdom", "Gold", "Adept Rune"} {
		byLook(LookOther, base)
	}
	for _, name := range s.ChangedItems() {
		if _, ok := s.KindOf(data.Items[name]); !ok {
			byLook(LookOther, name)
		}
	}

	// ofKind checks every rarity of one base type, with and without quality and sockets, and at the edges of its levels.
	// Defence is the place of its defence in the build's list, for armour.
	ofKind := func(kind Kind, base string, defence int) {
		if base == "" {
			return
		}
		rule := s.Kinds[kind.ID]
		if rule.Impossible() {
			return // the page warns about it
		}
		for _, rarity := range kind.Rarities {
			at := func(shown bool, area, itemLevel int, more ...string) {
				if look := s.lookOf(base, ""); look != "" {
					shown = !s.hides(look) // a single item's own treatment comes first
				}
				properties := append([]string{"Rarity", rarity}, more...)
				if rule.HasLevels() {
					properties = append(properties, "AreaLevel", strconv.Itoa(area), "ItemLevel", strconv.Itoa(itemLevel))
				}
				add(shown, base, properties...)
			}
			shown := s.Shows(kind, rarity)
			if _, chosen := s.Kinds[kind.ID].Show[rarity]; !chosen {
				looks := kind.looks(rarity, len(s.Defences))
				shown = !s.hides(looks[min(defence, len(looks)-1)])
			}
			area := max(rule.From, Levels.Min)
			limit := 0 // of this class, for magic items without sockets or quality
			if rarity == Magic {
				limit = s.RuleFor(kind).Magic[data.Items[base].Classes[0]]
			}
			if limit > Levels.Min {
				at(shown, area, max(limit, rule.ItemLevel))
				at(false, area, limit-1)
				if rule.ItemLevel < limit {
					at(!s.hides(LookMagicUseful), area, limit-1, "Quality", "5")
					at(!s.hides(LookMagicUseful), area, limit-1, "Sockets", "1")
				}
			}
			at(shown, area, Levels.Max)
			if kind.Gear && (rarity == Normal || rarity == Magic) {
				improved := s.showsImproved(kind, rarity)
				at(improved, area, Levels.Max, "Quality", "5")
				at(improved, area, Levels.Max, "Sockets", "1")
			}
			limited := shown && rarity == Unique // levels never hide a unique
			if rule.From > Levels.Min {
				at(limited, rule.From-1, Levels.Max)
			}
			if rule.To > 0 {
				at(shown, rule.To, Levels.Max)
				at(limited, rule.To+1, Levels.Max)
			}
			if rule.ItemLevel > Levels.Min {
				at(shown && rule.ItemLevel >= limit, area, rule.ItemLevel)
				at(limited, area, rule.ItemLevel-1)
			}
		}
	}
	for _, kind := range Kinds {
		if kind.Gear {
			continue
		}
		base := example.ofClass(kind.ID)
		if kind.Outgrows {
			base = example.ofKind(kind, 1) // the best, which is never outgrown
			if rule := s.Kinds[kind.ID]; rule.Outgrown && !rule.Impossible() {
				weakest := example.ofKind(kind, 0)
				unique, magic := s.Shows(kind, Unique), false
				if look := s.lookOf(weakest, ""); look != "" {
					unique, magic = !s.hides(look), !s.hides(look)
				}
				add(unique, weakest, "Rarity", Unique, "AreaLevel", "100", "ItemLevel", "100")
				add(magic, weakest, "Rarity", Magic, "AreaLevel", "100", "ItemLevel", "100")
			}
		}
		ofKind(kind, base, 0)
	}
	// Place is where the build lists it, or below zero if it does not.
	gear := func(own string, place int, base string) {
		if place < 0 {
			own = KindOtherGear
		}
		kind, _ := kindByID(own)
		ofKind(kind, base, max(place, 0))
	}
	for _, class := range GearClasses {
		gear(KindWeapons, slices.Index(s.Gear, class), example.ofClass(class))
	}
	for _, defence := range Defences {
		gear(KindArmour, slices.Index(s.Defences, defence), example.boots(defence))
	}
	return cases
}

// showsImproved reports whether the player sees white or magic gear that has sockets or quality.
// Hiding a rarity does not hide these: they can be scrapped or improved.
func (s Settings) showsImproved(k Kind, rarity string) bool {
	_, chosen := s.Kinds[k.ID].Show[rarity]
	switch {
	case rarity == Normal:
		return !s.hides(LookWhiteUseful)
	case k.ID == KindOtherGear || chosen && !s.Shows(k, rarity) && s.shownByDefault(k, rarity):
		return !s.hides(LookMagicUseful)
	}
	return s.Shows(k, rarity)
}
