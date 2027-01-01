package starter

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// The ways to treat a single item, besides moving it to a currency group by that group's look.
const (
	TreatOwn    = "own"    // its own look
	TreatHide   = "hide"   // never shown
	TreatNormal = "normal" // whatever the rules for its kind say
)

// Treatments are the choices for Settings.Items.
var Treatments = []string{LookJackpot, LookValuable, LookCrafting, TreatOwn, TreatHide, TreatNormal}

// currencyGroup is a set of items that share a look because they are worth about the same.
type currencyGroup struct {
	look  string
	items []string
}

var currencyGroups = []currencyGroup{
	{LookJackpot, []string{
		"Mirror of Kalandra", "Hinekora's Lock", "Perfect Chaos Orb", "Fracturing Orb", "Orb of Extraction",
		"Perfect Exalted Orb", "Architect's Orb", "Vaal Catalysing Infuser", "Vaal Cultivation Orb", "Divine Orb",
		"Vaal Blacksmith's Infuser", "Core Destabiliser", "Orb of Annulment", "Crystallised Corruption",
		"Kamasa's Orb of Sacrifice", "Perfect Jeweller's Orb",
	}},
	{LookValuable, []string{
		"Greater Chaos Orb", "Cryptic Key", "Ancient Infuser", "Perfect Orb of Augmentation", "Vaal Armourer's Infuser",
		"Kopec's Orb of Sacrifice", "Chaos Orb", "Perfect Regal Orb", "Yugul's Orb of Sacrifice", "Perfect Orb of Transmutation",
	}},
	{LookCrafting, []string{
		"Exalted Orb", "Greater Exalted Orb", "Regal Orb", "Greater Regal Orb", "Orb of Chance", "Yaomac's Orb of Sacrifice",
		"Gemcutter's Prism", "Vaal Orb", "Greater Jeweller's Orb", "Orb of Alchemy", "Artificer's Orb",
	}},
}

// ItemLook is the look ID of an item with its own rule.
func ItemLook(name string) string { return "item:" + name }

// LookName says in words which drops have a look.
func LookName(look string) string {
	if item, ok := strings.CutPrefix(look, "item:"); ok {
		return item
	}
	if kind, rarity, ok := parseKindLook(look); ok {
		return RarityNames[rarity] + " " + kind.name()
	}
	return LookNames[look]
}

// ValidItemName reports whether a rule can name the item. The syntax has no way to write a quote.
func ValidItemName(name string) bool { return name != "" && !strings.ContainsAny(name, "\"\r\n") }

func (s Settings) checkItems() error {
	for name, treatment := range s.Items {
		if !ValidItemName(name) {
			return fmt.Errorf("a rule cannot name the item %q", name)
		}
		if !slices.Contains(Treatments, treatment) {
			return fmt.Errorf("unknown treatment %q for %s", treatment, name)
		}
	}
	return nil
}

// hasRule reports whether the item gets a block of its own.
func (s Settings) hasRule(name string) bool {
	return s.Items[name] == TreatOwn || s.Items[name] == TreatHide
}

func defaultTreatment(name string) string {
	for _, group := range currencyGroups {
		if slices.Contains(group.items, name) {
			return group.look
		}
	}
	return TreatNormal
}

// UsualTreatments are the defaults of the items that are something special.
func UsualTreatments() map[string]string {
	usual := map[string]string{}
	for _, group := range currencyGroups {
		for _, name := range group.items {
			usual[name] = group.look
		}
	}
	return usual
}

// Treatment is how the filter treats a single item.
func (s Settings) Treatment(name string) string {
	if treatment, ok := s.Items[name]; ok {
		return treatment
	}
	return defaultTreatment(name)
}

// ChangedItems are the items that the player treats differently from the default, in name order.
func (s Settings) ChangedItems() []string {
	changed := []string{}
	for _, name := range slices.Sorted(maps.Keys(s.Items)) {
		if s.Items[name] != defaultTreatment(name) {
			changed = append(changed, name)
		}
	}
	return changed
}

// GroupItems lists what is in every currency group: the defaults that were not moved, then what was added.
func (s Settings) GroupItems() map[string][]string {
	groups := map[string][]string{}
	for _, group := range currencyGroups {
		items := []string{}
		for _, name := range group.items {
			if s.Treatment(name) == group.look {
				items = append(items, name)
			}
		}
		for _, name := range s.ChangedItems() {
			if s.Items[name] == group.look {
				items = append(items, name)
			}
		}
		groups[group.look] = items
	}
	return groups
}

// lookOf is the look that a drop ends up with, given the one its kind would have.
func (s Settings) lookOf(name, usual string) string {
	switch treatment := s.Treatment(name); treatment {
	case TreatOwn, TreatHide:
		return ItemLook(name)
	case TreatNormal:
		if defaultTreatment(name) != TreatNormal {
			return LookOther // taken out of its currency group
		}
		return usual
	default:
		return treatment
	}
}

// singleItems are the rules for one item. They come first, so nothing else can decide.
func singleItems(s Settings) section {
	section := section{file: "05-single-items.filter", notes: []string{"Rules for one item. They come before everything else."}}
	styles := currencyStyles(s.Theme)
	for _, name := range s.ChangedItems() {
		if !s.hasRule(name) {
			continue
		}
		look, ok := styles[defaultTreatment(name)] // start from how it looked
		if !ok {
			look = style{size: 28}
		}
		section.blocks = append(section.blocks, block{
			id: ItemLook(name), comment: "only " + name, hide: s.Items[name] == TreatHide,
			when: []string{equals("BaseType", name)}, style: look,
		})
	}
	return section
}

func currency(s Settings) section {
	section := section{
		file: "10-currency.filter",
		notes: []string{
			"Groups follow poe.ninja prices for Conquerors of Wraeclast on 2026-12-30, unless the player moved an item:",
			"jackpot is worth over 100 Exalted Orbs, valuable is worth 10 to 100.",
		},
	}
	styles, items := currencyStyles(s.Theme), s.GroupItems()
	for _, group := range currencyGroups {
		if len(items[group.look]) > 0 {
			section.blocks = append(section.blocks, block{
				id: group.look, comment: strings.ToLower(LookNames[group.look]),
				when: []string{equals("BaseType", items[group.look]...)}, style: styles[group.look],
			})
		}
	}
	return section
}

func currencyStyles(t theme.Theme) map[string]style {
	return map[string]style{
		LookJackpot: {
			size: 40, text: shade(t, 132, 8, 16), border: shade(t, 132, 8, 16),
			background: &background{rgb(232, 222, 202), 255},
			sound:      sound{6, 160}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Star"},
		},
		LookValuable: {
			size: 35, text: text(t, theme.Currency), border: matching(t, theme.Currency, 200, 186, 160),
			background: &background{*shade(t, 34, 20, 18), 205},
			sound:      sound{1, 100}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Circle"},
		},
		LookCrafting: {
			size: 30, text: matching(t, theme.Currency, 212, 200, 178), border: matching(t, theme.Currency, 112, 92, 74),
			sound: sound{2, 40}, icon: icon{2, t.GameColor(), "Circle"},
		},
	}
}
