package starter

import (
	"slices"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/theme"
)

// section is one source file of the filter.
type section struct {
	file   string
	notes  []string
	blocks []block
}

// block is one Show or Hide rule. The first block that matches a drop decides.
type block struct {
	comment string
	hide    bool
	when    []string // conditions, all of which must hold
	style   style
}

// style is how a rule makes a drop look and sound. Zero values are left to the game.
type style struct {
	size       int
	text       *palette.Color
	border     *palette.Color
	background *background
	sound      sound
	beam       string // a colour, or a colour and Temp for a beam that fades
	icon       icon
}

type background struct {
	color palette.Color
	alpha uint8
}

type sound struct{ id, volume int }

type icon struct {
	size         int // 0 is the largest
	color, shape string
}

func rgb(r, g, b uint8) palette.Color { return palette.Color{R: r, G: g, B: b} }

// rules are all the sections, in the order the game reads them.
//
// Two rules of design hold everywhere: text colour tells what a drop is, and gear
// carries the accent only if the build can use it.
func rules(s Settings) []section {
	return []section{
		currency(s.Theme),
		uniquesGemsQuest(s),
		rares(s),
		plainGear(s),
		everythingElse(s.Theme),
	}
}

func currency(t theme.Theme) section {
	return section{
		file:  "10-currency.filter",
		notes: []string{"Tiers follow poe.ninja prices for Conquerors of Wraeclast on 2026-12-30."},
		blocks: []block{{
			comment: "jackpot: worth over 100 Exalted Orbs",
			when: []string{equals("BaseType", "Mirror of Kalandra", "Hinekora's Lock", "Perfect Chaos Orb", "Fracturing Orb",
				"Orb of Extraction", "Perfect Exalted Orb", "Architect's Orb", "Vaal Catalysing Infuser", "Vaal Cultivation Orb",
				"Divine Orb", "Vaal Blacksmith's Infuser", "Core Destabiliser", "Orb of Annulment", "Crystallised Corruption",
				"Kamasa's Orb of Sacrifice", "Perfect Jeweller's Orb")},
			style: style{
				size: 40, text: shade(t, 132, 8, 16), border: shade(t, 132, 8, 16),
				background: &background{rgb(232, 222, 202), 255},
				sound:      sound{6, 160}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Star"},
			},
		}, {
			comment: "valuable: worth 10 to 100 Exalted Orbs",
			when: []string{equals("BaseType", "Greater Chaos Orb", "Cryptic Key", "Ancient Infuser", "Perfect Orb of Augmentation",
				"Vaal Armourer's Infuser", "Kopec's Orb of Sacrifice", "Chaos Orb", "Perfect Regal Orb", "Yugul's Orb of Sacrifice",
				"Perfect Orb of Transmutation")},
			style: style{
				size: 35, text: text(t, theme.Currency), border: matching(t, theme.Currency, 200, 186, 160),
				background: &background{*shade(t, 34, 20, 18), 205},
				sound:      sound{1, 100}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Circle"},
			},
		}, {
			comment: "good for crafting",
			when: []string{equals("BaseType", "Exalted Orb", "Greater Exalted Orb", "Regal Orb", "Greater Regal Orb", "Orb of Chance",
				"Yaomac's Orb of Sacrifice", "Gemcutter's Prism", "Vaal Orb", "Greater Jeweller's Orb", "Orb of Alchemy", "Artificer's Orb")},
			style: style{
				size: 30, text: matching(t, theme.Currency, 212, 200, 178), border: matching(t, theme.Currency, 112, 92, 74),
				sound: sound{2, 40}, icon: icon{2, t.GameColor(), "Circle"},
			},
		}},
	}
}

func uniquesGemsQuest(s Settings) section {
	t := s.Theme
	blocks := forBuild(s, "unique", "Unique", style{
		size: 37, text: text(t, theme.Unique), border: shade(t, 214, 40, 44),
		background: &background{*shade(t, 38, 4, 8), 215},
		sound:      sound{5, 130}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Star"},
	})
	return section{file: "20-uniques-gems-quest.filter", blocks: append(blocks, block{
		comment: "other uniques: jewellery, and gear for other builds",
		when:    []string{"Rarity Unique"},
		style: style{
			size: 35, text: text(t, theme.Unique), border: matching(t, theme.Unique, 190, 104, 50),
			background: &background{rgb(24, 14, 10), 205},
			sound:      sound{5, 110}, beam: "Brown", icon: icon{0, "Brown", "Star"},
		},
	}, block{
		comment: "uncut gems",
		when:    []string{"BaseType " + quote("Uncut Skill Gem", "Uncut Support Gem", "Uncut Spirit Gem")},
		style: style{
			size: 30, text: text(t, theme.Gem), border: matching(t, theme.Gem, 62, 104, 100),
			sound: sound{2, 40}, icon: icon{2, "Cyan", "Triangle"},
		},
	}, block{
		comment: "quest items",
		when:    []string{equals("Class", "Quest Items")},
		style: style{
			size: 32, text: text(t, theme.Quest), border: matching(t, theme.Quest, 76, 114, 72),
			icon: icon{1, "Green", "Hexagon"},
		},
	})}
}

func rares(s Settings) section {
	t := s.Theme
	gold := text(t, theme.Rare)
	var blocks []block
	if len(s.Gear) > 0 {
		blocks = append(blocks, block{
			comment: "rare weapons and off-hands for the build",
			when:    []string{equals("Class", s.Gear...), "Rarity Rare"},
			style: style{
				size: 33, text: gold, border: shade(t, 214, 40, 44), background: &background{*shade(t, 58, 4, 10), 205},
				sound: sound{16, 75}, beam: t.GameColor() + " Temp", icon: icon{1, t.GameColor(), s.Icon},
			},
		})
	}
	for i, defence := range s.Defences {
		b := block{
			comment: "rare armour, the goal: " + defence,
			when:    append([]string{equals("Class", armourClasses...), "Rarity Rare"}, needs(defence)...),
			style: style{
				size: 32, text: gold, border: shade(t, 180, 34, 38), background: &background{*shade(t, 38, 4, 8), 200},
				sound: sound{11, 55}, icon: icon{1, t.GameColor(), s.Icon},
			},
		}
		if i > 0 {
			b.comment = "rare armour, also fine: " + defence
			b.style = style{
				size: 30, text: gold, border: shade(t, 120, 32, 34), background: &background{*shade(t, 20, 4, 6), 195},
				icon: icon{2, t.GameColor(), s.Icon},
			}
		}
		blocks = append(blocks, b)
	}
	return section{
		file: "30-rares.filter",
		notes: []string{
			"Text colour always shows the rarity. A background tinted with the accent is only ever used for the build.",
			"The build: " + strings.Join(s.Gear, ", ") + ". Defences: " + strings.Join(s.Defences, ", ") + ".",
		},
		blocks: append(blocks, block{
			comment: "rare jewellery and jewels, any build can use these",
			when:    []string{equals("Class", "Rings", "Amulets", "Belts", "Jewels"), "Rarity Rare"},
			style: style{
				size: 30, text: gold, border: shade(t, 132, 38, 40),
				sound: sound{12, 40}, icon: icon{2, t.GameColor(), s.Icon},
			},
		}, block{
			comment: "other rare gear: quiet, but easy to click",
			when:    []string{allGear(), "Rarity Rare"},
			style:   style{size: 26, text: faint(t, theme.Rare)},
		}),
	}
}

func plainGear(s Settings) section {
	t := s.Theme
	black := &background{rgb(0, 0, 0), 185}
	useful := rgb(110, 98, 88)
	magic := style{size: 27, text: faint(t, theme.Magic), border: &useful, background: black}
	white := style{size: 27, text: text(t, theme.White), border: &useful}

	blocks := append(forBuild(s, "magic", "Magic", style{
		size: 28, text: text(t, theme.Magic), border: shade(t, 150, 44, 50), background: black,
	}),
		block{comment: "magic with sockets: scrap or improve", when: []string{allGear(), "Rarity Magic", "Sockets > 0"}, style: magic},
		block{comment: "magic with quality: scrap or improve", when: []string{allGear(), "Rarity Magic", "Quality > 0"}, style: magic},
		block{comment: "sockets: scrap or improve", when: []string{allGear(), "Sockets > 0"}, style: white},
		block{comment: "quality: scrap or improve", when: []string{allGear(), "Quality > 0"}, style: white},
	)
	notes := []string{"The items for the build come first, so quality or sockets never cost them the accent border."}
	hide := block{hide: true, comment: "plain white gear", when: []string{allGear(), "Rarity Normal"}}
	if s.Hide == HideWhiteAndOffBuild {
		hide = block{hide: true, comment: "plain white gear, and plain magic gear for other builds",
			when: []string{allGear(), "Rarity Normal Magic"}}
	}
	if s.Hide != HideNothing {
		notes = append([]string{"Only the last block of this file hides anything. Everything it does not match is shown."}, notes...)
		blocks = append(blocks, hide)
	}
	return section{file: "40-plain-gear.filter", notes: notes, blocks: blocks}
}

func everythingElse(t theme.Theme) section {
	return section{file: "90-everything-else.filter", blocks: []block{{
		comment: "other magic items: flasks, charms, jewellery",
		when:    []string{"Rarity Magic"},
		style:   style{size: 28, text: faint(t, theme.Magic), background: &background{rgb(0, 0, 0), 185}},
	}, {
		comment: "anything without a rule stays visible, only smaller",
		style:   style{size: 28},
	}}}
}

// forBuild gives one look to everything of a rarity that the build can use.
func forBuild(s Settings, label, rarity string, look style) []block {
	var blocks []block
	if len(s.Gear) > 0 {
		blocks = append(blocks, block{
			comment: label + " weapons and off-hands for the build",
			when:    []string{equals("Class", s.Gear...), "Rarity " + rarity}, style: look,
		})
	}
	for _, defence := range s.Defences {
		blocks = append(blocks, block{
			comment: label + " armour for the build: " + defence,
			when:    append([]string{equals("Class", armourClasses...), "Rarity " + rarity}, needs(defence)...), style: look,
		})
	}
	return blocks
}

// needs turns a defence like armour+evasion into conditions. Defences that are not named must be zero.
func needs(defence string) []string {
	has := strings.Split(defence, "+")
	var conditions []string
	for _, d := range []struct{ name, condition string }{
		{"armour", "BaseArmour"}, {"evasion", "BaseEvasion"}, {"energy-shield", "BaseEnergyShield"},
	} {
		value := " 0"
		if slices.Contains(has, d.name) {
			value = " > 0"
		}
		conditions = append(conditions, d.condition+value)
	}
	return conditions
}

func allGear() string { return equals("Class", slices.Concat(armourClasses, GearClasses)...) }

func equals(property string, values ...string) string { return property + " == " + quote(values...) }

func quote(values ...string) string { return `"` + strings.Join(values, `" "`) + `"` }

// The colour helpers return pointers, because a style can leave a colour to the game.

func shade(t theme.Theme, r, g, b uint8) *palette.Color { return pointer(t.Shade(rgb(r, g, b))) }

func text(t theme.Theme, kind string) *palette.Color { return pointer(t.TextColor(kind)) }

func faint(t theme.Theme, kind string) *palette.Color { return pointer(t.Faint(kind)) }

func matching(t theme.Theme, kind string, r, g, b uint8) *palette.Color {
	return pointer(t.Matching(kind, rgb(r, g, b)))
}

func pointer(c palette.Color) *palette.Color { return &c }
