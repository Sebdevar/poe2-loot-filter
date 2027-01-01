package starter

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// The rarities of an item, in the game's words.
const (
	Normal = "Normal"
	Magic  = "Magic"
	Rare   = "Rare"
	Unique = "Unique"
)

// Rarities are all of them, from worst to best.
var Rarities = []string{Normal, Magic, Rare, Unique}

// RarityNames are the words players use.
var RarityNames = map[string]string{Normal: "White", Magic: "Magic", Rare: "Rare", Unique: "Unique"}

// Kind is a type of item whose rarities and levels a player can choose.
type Kind struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Group    string   `json:"group"`
	Rarities []string `json:"rarities"` // the ones that exist
	Gear     bool     `json:"gear"`     // weapons and armour, which the build decides about
	Outgrows bool     `json:"outgrows"` // has weaker and better versions, such as flasks
	PerClass bool     `json:"perClass"` // its magic items can have a lowest item level for each class
}

// The kinds that are not simply one class of items.
const (
	KindWeapons   = "weapons"
	KindArmour    = "armour"
	KindOtherGear = "other-gear"
)

// The groups of kinds, which are also groups in the preview.
const (
	GroupBuild  = "For your build"
	GroupAny    = "Any build can use these"
	GroupOthers = "For other builds"
)

// Kinds are all the kinds. The ID of most is their class.
// Flasks and charms are never rare. Whether white jewels exist is not confirmed, so they stay visible.
var Kinds = []Kind{
	{ID: KindWeapons, Label: "Weapons", Group: GroupBuild, Rarities: Rarities, Gear: true, PerClass: true},
	{ID: KindArmour, Label: "Armour", Group: GroupBuild, Rarities: Rarities, Gear: true},
	{ID: "Rings", Label: "Rings", Group: GroupAny, Rarities: Rarities},
	{ID: "Amulets", Label: "Amulets", Group: GroupAny, Rarities: Rarities},
	{ID: "Belts", Label: "Belts", Group: GroupAny, Rarities: Rarities},
	{ID: "Jewels", Label: "Jewels", Group: GroupAny, Rarities: []string{Magic, Rare, Unique}},
	{ID: "Life Flasks", Label: "Life flasks", Group: GroupAny, Rarities: []string{Normal, Magic, Unique}, Outgrows: true},
	{ID: "Mana Flasks", Label: "Mana flasks", Group: GroupAny, Rarities: []string{Normal, Magic, Unique}, Outgrows: true},
	{ID: "Charms", Label: "Charms", Group: GroupAny, Rarities: []string{Normal, Magic, Unique}},
	{ID: KindOtherGear, Label: "All other gear", Group: GroupOthers, Rarities: Rarities, Gear: true},
}

func kindByID(id string) (Kind, bool) {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.ID == id })
	if i < 0 {
		return Kind{}, false
	}
	return Kinds[i], true
}

// KindRule is what a player chose for one kind. Zero values keep the default.
type KindRule struct {
	Show      map[string]bool `json:"show,omitempty"`      // by rarity
	From      int             `json:"from,omitempty"`      // the lowest area level where it shows
	To        int             `json:"to,omitempty"`        // the highest one
	ItemLevel int             `json:"itemLevel,omitempty"` // the lowest item level that shows
	Outgrown  bool            `json:"outgrown,omitempty"`  // hide versions that are too weak by now
	Magic     map[string]int  `json:"magic,omitempty"`     // the lowest item level that shows for plain magic items, by class
}

// Levels are the choices for the levels in a KindRule.
var Levels = Range{1, 100}

// HasLevels reports whether the area or the item level matters. That never hides a unique.
func (r KindRule) HasLevels() bool { return r.UsesArea() || r.UsesItem() }

// UsesArea reports whether the area level matters.
func (r KindRule) UsesArea() bool { return r.From > 0 || r.To > 0 || r.Outgrown }

// UsesItem reports whether the item level matters.
func (r KindRule) UsesItem() bool { return r.ItemLevel > 0 || len(r.Magic) > 0 }

// Steps are the levels from which the rule can do something else than one level lower,
// beginning with the lowest level there is.
func (r KindRule) Steps() []int {
	steps := []int{Levels.Min, r.From, r.To + 1, r.ItemLevel}
	if r.Outgrown {
		for _, next := range flaskSizes[1:] {
			steps = append(steps, next.level+outgrownAfter)
		}
	}
	steps = slices.AppendSeq(steps, maps.Values(r.Magic))
	steps = slices.DeleteFunc(steps, func(level int) bool { return level < Levels.Min || level > Levels.Max })
	slices.Sort(steps)
	return slices.Compact(steps)
}

// Impossible reports whether no area level is both high and low enough.
func (r KindRule) Impossible() bool { return r.To > 0 && r.From > r.To }

func (s Settings) checkKinds() error {
	for id, rule := range s.Kinds {
		kind, ok := kindByID(id)
		if !ok {
			return fmt.Errorf("unknown kind of item %q", id)
		}
		for rarity := range rule.Show {
			if !slices.Contains(kind.Rarities, rarity) {
				return fmt.Errorf("%s cannot be %q", kind.Label, rarity)
			}
		}
		for class := range rule.Magic {
			if !kind.PerClass || !slices.Contains(GearClasses, class) {
				return fmt.Errorf("%s have no levels for %q", kind.Label, class)
			}
		}
		for _, level := range slices.AppendSeq([]int{rule.From, rule.To, rule.ItemLevel}, maps.Values(rule.Magic)) {
			if level != 0 && (level < Levels.Min || level > Levels.Max) {
				return fmt.Errorf("levels must be from %d to %d", Levels.Min, Levels.Max)
			}
		}
		if rule.Outgrown && !kind.Outgrows {
			return fmt.Errorf("%s have no weaker versions", kind.Label)
		}
	}
	return nil
}

// KindLook is the look ID of one rarity of one kind, for kinds that are not gear.
// It starts as the look that several kinds share, and can be changed on its own.
func KindLook(kind, rarity string) string { return "kind:" + kind + ":" + rarity }

// parseKindLook is the reverse of KindLook.
func parseKindLook(look string) (kind Kind, rarity string, ok bool) {
	parts := strings.Split(look, ":")
	if len(parts) != 3 || parts[0] != "kind" {
		return Kind{}, "", false
	}
	kind, known := kindByID(parts[1])
	return kind, parts[2], known && !kind.Gear && slices.Contains(kind.Rarities, parts[2])
}

// SharedLook is the look that a KindLook starts from, or empty for any other look.
func SharedLook(look string) string {
	if kind, rarity, ok := parseKindLook(look); ok {
		return kind.looks(rarity, 1)[0]
	}
	return ""
}

// looks are the looks that the rarity has without any choice of the player. Only rare
// armour has more than one: the first of the build's defences is the goal.
func (k Kind) looks(rarity string, defences int) []string {
	switch k.ID {
	case KindWeapons:
		return []string{map[string]string{Normal: LookPlainWhite, Magic: LookMagicBuild, Rare: LookRareWeapon, Unique: LookUniqueBuild}[rarity]}
	case KindArmour:
		if rarity == Rare {
			looks := []string{LookRareGoal}
			for range defences - 1 {
				looks = append(looks, LookRareFine)
			}
			return looks
		}
		return []string{map[string]string{Normal: LookPlainWhite, Magic: LookMagicBuild, Unique: LookUniqueBuild}[rarity]}
	case KindOtherGear:
		return []string{map[string]string{Normal: LookPlainWhite, Magic: LookPlainMagic, Rare: LookRare, Unique: LookUnique}[rarity]}
	}
	return []string{map[string]string{Normal: LookOther, Magic: LookMagic, Rare: LookRareJewellery, Unique: LookUnique}[rarity]}
}

// LooksOf lists the looks to edit for a rarity of a kind.
func (s Settings) LooksOf(k Kind, rarity string) []string {
	if !k.Gear {
		return []string{KindLook(k.ID, rarity)}
	}
	return slices.Compact(k.looks(rarity, len(s.Defences)))
}

// shownByDefault is what happens to a rarity of a kind without a choice of its own.
func (s Settings) shownByDefault(k Kind, rarity string) bool {
	return !slices.ContainsFunc(k.looks(rarity, len(s.Defences)), s.hides)
}

// Shows reports whether the player sees a rarity of a kind. Levels can still hide some.
func (s Settings) Shows(k Kind, rarity string) bool {
	if show, chosen := s.Kinds[k.ID].Show[rarity]; chosen {
		return show
	}
	return s.shownByDefault(k, rarity)
}

// differs reports whether the player's choice changes anything for a rarity of a kind.
func (s Settings) differs(k Kind, rarity string) bool {
	show, chosen := s.Kinds[k.ID].Show[rarity]
	return chosen && slices.ContainsFunc(k.looks(rarity, len(s.Defences)), func(look string) bool { return s.hides(look) == show })
}

// ShowsAny reports whether the player sees any rarity of a kind, apart from uniques.
func (s Settings) ShowsAny(k Kind) bool {
	return slices.ContainsFunc(k.Rarities, func(rarity string) bool { return rarity != Unique && s.Shows(k, rarity) })
}

// Choose shows or hides rarities of some kinds. No rarities means all but uniques,
// because hiding those must be a choice of its own.
func (s Settings) Choose(kinds, rarities []string, show bool) (Settings, error) {
	s.Kinds, s.Changes = maps.Clone(s.Kinds), maps.Clone(s.Changes)
	if s.Kinds == nil {
		s.Kinds = map[string]KindRule{}
	}
	for _, id := range kinds {
		kind, ok := kindByID(id)
		if !ok {
			return s, fmt.Errorf("unknown kind of item %q", id)
		}
		rule := s.Kinds[id]
		rule.Show = maps.Clone(rule.Show)
		if rule.Show == nil {
			rule.Show = map[string]bool{}
		}
		for _, rarity := range kind.Rarities {
			if !slices.Contains(rarities, rarity) && (len(rarities) > 0 || rarity == Unique) {
				continue
			}
			s.forgetShow(kind, rarity)
			if show == s.shownByDefault(kind, rarity) {
				delete(rule.Show, rarity)
			} else {
				rule.Show[rarity] = show
			}
		}
		s.setRule(id, rule)
	}
	return s, nil
}

// setRule keeps a rule only if it says anything.
func (s Settings) setRule(kind string, rule KindRule) {
	if len(rule.Show) == 0 && !rule.HasLevels() {
		delete(s.Kinds, kind)
		return
	}
	s.Kinds[kind] = rule
}

// setChange keeps a change only if it says anything.
func (s Settings) setChange(look string, change Change) {
	if change == (Change{}) {
		delete(s.Changes, look)
		return
	}
	s.Changes[look] = change
}

// WithOutgrown shows or hides the versions that are too weak by now, for every kind that has them.
func (s Settings) WithOutgrown(show bool) Settings {
	s.Kinds = maps.Clone(s.Kinds)
	if s.Kinds == nil {
		s.Kinds = map[string]KindRule{}
	}
	for _, kind := range Kinds {
		if kind.Outgrows {
			rule := s.Kinds[kind.ID]
			rule.Outgrown = !show
			s.setRule(kind.ID, rule)
		}
	}
	return s
}

// forgetShow removes an older choice about looks that only rare gear of this kind has.
// The new choice replaces it.
func (s Settings) forgetShow(k Kind, rarity string) {
	if !k.Gear || rarity != Rare {
		return
	}
	for _, look := range k.looks(rarity, len(Defences)) {
		if change, ok := s.Changes[look]; ok {
			change.Show = nil
			s.setChange(look, change)
		}
	}
}

// KindOf is the kind that an item belongs to for this build, if any.
func (s Settings) KindOf(item gamedata.Item) (Kind, bool) {
	class, id := item.Classes[0], ""
	switch {
	case slices.Contains(armourClasses, class):
		id = KindOtherGear
		if slices.Contains(s.Defences, defence(item)) {
			id = KindArmour
		}
	case slices.Contains(GearClasses, class):
		id = KindOtherGear
		if slices.Contains(s.Gear, class) {
			id = KindWeapons
		}
	default:
		id = class
	}
	return kindByID(id)
}

// Decides says what a player would change about an item, given the look ID of the rule that
// decided about it: a look and, if the rarity of a kind decides whether it shows, that kind.
func (s Settings) Decides(rule string, item gamedata.Item, rarity string) (look, kind string) {
	k, ok := s.KindOf(item)
	if !ok || !slices.Contains(k.Rarities, rarity) {
		return rule, ""
	}
	looks := k.looks(rarity, len(s.Defences))
	look = looks[0]
	if k.ID == KindArmour {
		look = looks[min(slices.Index(s.Defences, defence(item)), len(looks)-1)]
	}
	_, _, own := parseKindLook(rule)
	if rule != look && !own && !strings.HasPrefix(rule, levelLook) {
		return rule, "" // a single item, or gear with sockets or quality
	}
	return look, k.ID
}

// conditions say which items belong to a kind. Each set needs rules of its own.
func (s Settings) conditions(k Kind) [][]string {
	var sets [][]string
	armour := func(defence string) {
		sets = append(sets, append([]string{equals("Class", armourClasses...)}, needs(defence)...))
	}
	switch k.ID {
	case KindWeapons:
		if len(s.Gear) > 0 {
			sets = append(sets, []string{equals("Class", s.Gear...)})
		}
	case KindArmour:
		for _, defence := range s.Defences {
			armour(defence)
		}
	case KindOtherGear:
		others := slices.DeleteFunc(slices.Clone(GearClasses), func(class string) bool { return slices.Contains(s.Gear, class) })
		if len(others) > 0 {
			sets = append(sets, []string{equals("Class", others...)})
		}
		// Some armour has all three defences or none, which no build asks for.
		for _, defence := range slices.Concat(Defences, []string{"armour+evasion+energy-shield", ""}) {
			if !slices.Contains(s.Defences, defence) {
				armour(defence)
			}
		}
	default:
		sets = append(sets, []string{equals("Class", k.ID)})
	}
	return sets
}

// RuleFor is the player's rule for a kind, without levels that have nothing to decide about:
// those of classes that the build does not use, or of magic items that are hidden anyway.
func (s Settings) RuleFor(k Kind) KindRule {
	rule := s.Kinds[k.ID]
	rule.Magic = maps.Clone(rule.Magic)
	maps.DeleteFunc(rule.Magic, func(class string, level int) bool {
		return level == 0 || !slices.Contains(s.Gear, class) || !s.Shows(k, Magic)
	})
	return rule
}

// limitMagic gives every class with a lowest item level for magic items a rule of its own.
// What is below falls through to the rules for sockets and quality.
func limitMagic(s Settings, sections []section) {
	weapons, _ := kindByID(KindWeapons)
	limits := s.RuleFor(weapons).Magic
	if len(limits) == 0 {
		return
	}
	for i := range sections {
		var blocks []block
		for _, b := range sections[i].blocks {
			if b.id != LookMagicBuild || b.kind != KindWeapons || b.hide || b.omit {
				blocks = append(blocks, b)
				continue
			}
			free := slices.DeleteFunc(slices.Clone(s.Gear), func(class string) bool { return limits[class] > 0 })
			if len(free) > 0 {
				b.when = []string{equals("Class", free...), "Rarity " + Magic}
				blocks = append(blocks, b)
			}
			for _, class := range s.Gear {
				if level := limits[class]; level > 0 {
					b.comment = fmt.Sprintf("magic %s from item level %d", strings.ToLower(class), level)
					b.when = []string{equals("Class", class), "Rarity " + Magic, fmt.Sprintf("ItemLevel >= %d", level)}
					blocks = append(blocks, b)
				}
			}
		}
		sections[i].blocks = blocks
	}
}

// belowMagicLimits hide the magic items that have neither a high enough item level, nor sockets or quality.
func belowMagicLimits(s Settings) []block {
	var blocks []block
	weapons, _ := kindByID(KindWeapons)
	limits := s.RuleFor(weapons).Magic
	for _, class := range s.Gear {
		if level := limits[class]; level > 0 {
			blocks = append(blocks, block{
				id: levelLook + KindWeapons, hide: true, extra: true,
				comment: fmt.Sprintf("magic %s: only from item level %d", strings.ToLower(class), level),
				when:    []string{equals("Class", class), "Rarity " + Magic, fmt.Sprintf("ItemLevel < %d", level)},
			})
		}
	}
	return blocks
}

// addChoices puts the rules for the player's choices about kinds between the usual ones.
func addChoices(s Settings, sections []section) []section {
	usual := map[string]block{}
	for _, section := range sections {
		for _, b := range section.blocks {
			if _, seen := usual[b.id]; !seen {
				usual[b.id] = b
			}
		}
	}
	early := levelRules(s)
	late := belowMagicLimits(s) // after the rules for sockets and quality, which count more than a plain item's rarity
	for _, kind := range Kinds {
		for _, rarity := range kind.Rarities {
			shown := s.Shows(kind, rarity)
			own, restyled := s.Changes[KindLook(kind.ID, rarity)]
			if !s.differs(kind, rarity) && !restyled {
				continue
			}
			looks := kind.looks(rarity, len(s.Defences))
			for i, conditions := range s.conditions(kind) {
				b := usual[looks[min(i, len(looks)-1)]]
				if !kind.Gear {
					b = own.apply(b)
					b.id = KindLook(kind.ID, rarity)
				}
				b.hide, b.extra, b.kind = !shown, true, kind.ID
				b.comment = "your choice: " + kind.Name(rarity)
				b.when = append(slices.Clone(conditions), "Rarity "+rarity)
				plain := kind.Gear && (rarity == Normal || rarity == Magic && (kind.ID == KindOtherGear || !shown))
				if plain {
					late = append(late, b)
				} else {
					early = append(early, b)
				}
			}
			if kind.Gear && rarity == Magic {
				omitMagic(sections, kind.ID)
			}
		}
	}
	for i := range sections {
		blocks := sections[i].blocks
		if at := slices.IndexFunc(blocks, func(b block) bool { return b.id == LookPlainMagic }); at >= 0 {
			sections[i].blocks = slices.Insert(blocks, at, late...)
		}
	}
	choices := section{file: "15-your-choices.filter", notes: []string{"Rarities and levels that you chose for a type of item."}, blocks: early}
	return slices.Insert(sections, 2, choices) // after single items and currency
}

// omitMagic leaves out the usual rule for magic gear of the build, because a choice replaces it.
func omitMagic(sections []section, kind string) {
	for _, section := range sections {
		for i, b := range section.blocks {
			if b.id == LookMagicBuild && b.kind == kind {
				section.blocks[i].omit = true
			}
		}
	}
}

const levelLook = "levels:" // and the kind: the look ID of rules that only hide

func levelRules(s Settings) []block {
	var blocks []block
	for _, kind := range Kinds {
		rule := s.Kinds[kind.ID]
		label := strings.ToLower(kind.Label)
		add := func(comment string, conditions ...string) {
			blocks = append(blocks, block{id: levelLook + kind.ID, comment: comment, hide: true, extra: true,
				when: append(conditions, "Rarity Normal Magic Rare")})
		}
		for _, conditions := range s.conditions(kind) {
			for _, limit := range []struct {
				level              int
				comment, condition string
			}{
				{rule.From, "%s: only from area level %d", "AreaLevel < %d"},
				{rule.To, "%s: only up to area level %d", "AreaLevel > %d"},
				{rule.ItemLevel, "%s: only from item level %d", "ItemLevel < %d"},
			} {
				if limit.level > 0 {
					add(fmt.Sprintf(limit.comment, label, limit.level), append(slices.Clone(conditions), fmt.Sprintf(limit.condition, limit.level))...)
				}
			}
		}
		if rule.Outgrown {
			for i, flask := range flaskSizes[:len(flaskSizes)-1] {
				name, level := flask.name+" "+strings.TrimSuffix(kind.ID, "s"), flaskSizes[i+1].level+outgrownAfter
				add(fmt.Sprintf("%s: outgrown from area level %d", label, level), equals("BaseType", name), fmt.Sprintf("AreaLevel >= %d", level))
			}
		}
	}
	return blocks
}

// A flask is outgrown once the next better one has been dropping for this many levels.
const outgrownAfter = 10

// flaskSizes are the same for life and mana flasks, with the area level from which they drop.
var flaskSizes = []struct {
	name  string
	level int
}{
	{"Lesser", 1}, {"Medium", 4}, {"Greater", 10}, {"Grand", 16}, {"Giant", 23},
	{"Colossal", 30}, {"Gargantuan", 40}, {"Transcendent", 50}, {"Ultimate", 60},
}

// Name says which rarity of the kind, like "rare rings".
func (k Kind) Name(rarity string) string {
	return strings.ToLower(RarityNames[rarity] + " " + k.name())
}

func (k Kind) name() string {
	if k.ID == KindOtherGear {
		return "gear for other builds"
	}
	return strings.ToLower(k.Label)
}

// Hidden says in words what the player's choices about kinds hide, as briefly as it can.
func (s Settings) Hidden() []string {
	var hidden []string
	for _, rarity := range Rarities {
		var hides, shows []string
		for _, kind := range Kinds {
			switch {
			case !slices.Contains(kind.Rarities, rarity):
			case s.Shows(kind, rarity):
				shows = append(shows, kind.name())
			default:
				hides = append(hides, kind.name())
			}
		}
		if len(hides) == 0 {
			continue
		}
		words := list(hides)
		if len(shows) < len(hides) {
			words = "equipment"
			if len(shows) > 0 {
				words += " except " + list(shows)
			}
		}
		hidden = append(hidden, strings.ToLower(RarityNames[rarity])+" "+words)
	}
	return append(hidden, s.hiddenByLevel()...)
}

func (s Settings) hiddenByLevel() []string {
	var hidden, outgrown []string
	for _, kind := range Kinds {
		rule := s.RuleFor(kind)
		if rule.Outgrown {
			outgrown = append(outgrown, kind.name())
		}
		if rule.Outgrown = false; rule.HasLevels() {
			hidden = append(hidden, "some "+kind.name()+", by level")
		}
	}
	if len(outgrown) > 0 {
		hidden = append(hidden, "outgrown "+list(outgrown))
	}
	return hidden
}

// list joins names like "rings, belts and charms".
func list(names []string) string {
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// OnlyInKinds reports whether all drops with this look belong to a kind, so that Hidden tells about them.
func OnlyInKinds(look string) bool {
	_, _, own := parseKindLook(look)
	return own || slices.Contains([]string{LookPlainWhite, LookPlainMagic, LookMagicBuild, LookUniqueBuild,
		LookRareWeapon, LookRareJewellery, LookRare}, look)
}
