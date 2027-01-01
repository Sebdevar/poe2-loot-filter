package starter

import (
	"slices"
	"strings"
)

// ImprovedLooks are the looks of white and magic gear that only shows because it has sockets or quality.
var ImprovedLooks = []string{LookMagicUseful, LookWhiteUseful}

// Improved says in words what happens to white and magic weapons and armour with sockets or quality.
func (s Settings) Improved() string {
	const (
		gear   = " weapons and armour with sockets or quality"
		reason = " still show, because you can scrap or improve them."
	)
	white, magic := !s.hides(LookWhiteUseful), !s.hides(LookMagicUseful)
	said := "White and magic" + gear + " are hidden."
	switch {
	case white && magic:
		said = "White and magic" + gear + reason
	case white:
		said = "White" + gear + reason + " Magic ones are hidden."
	case magic:
		said = "Magic" + gear + reason + " White ones are hidden."
	}
	exceptions := s.improvedExceptions()
	if len(exceptions) > 0 {
		outcome := "still show"
		if magic {
			outcome = "are hidden"
		}
		said += " But magic " + strings.Join(exceptions, " and ") + " for your build " + outcome + "."
	}
	if (white || magic || len(exceptions) > 0) && s.levelsHideImproved() {
		said += " The levels you chose can still hide some."
	}
	return said
}

// HidesOnlySome reports whether drops that a hidden look is named after can still show, because gear for
// the build has a rule of its own.
func (s Settings) HidesOnlySome(look string) bool {
	return look == LookMagicUseful && s.hides(look) && len(s.improvedExceptions()) > 0
}

// improvedExceptions are the kinds whose magic items do not follow LookMagicUseful, sockets or not:
// gear for the build has a rule of its own, which comes first.
func (s Settings) improvedExceptions() []string {
	var names []string
	for _, kind := range s.gearKinds() {
		if s.showsImproved(kind, Magic) == s.hides(LookMagicUseful) {
			names = append(names, kind.name())
		}
	}
	return names
}

// levelsHideImproved reports whether a level can hide gear with sockets or quality. Below the lowest
// item level for the magic items of a class, LookMagicUseful decides.
func (s Settings) levelsHideImproved() bool {
	return slices.ContainsFunc(s.gearKinds(), func(kind Kind) bool {
		rule := s.RuleFor(kind)
		return rule.From > 0 || rule.To > 0 || rule.ItemLevel > 0 || len(rule.Magic) > 0 && s.hides(LookMagicUseful)
	})
}

// gearKinds are the kinds of weapons and armour that have any items for this build.
func (s Settings) gearKinds() []Kind {
	return slices.DeleteFunc(slices.Clone(Kinds), func(k Kind) bool { return !k.Gear || len(s.conditions(k)) == 0 })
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
