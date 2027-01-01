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
	id      string // the look, one of the constants in looks.go
	comment string // names the drops. A reason would be wrong once the player hides or moves them
	hide    bool
	when    []string // conditions, all of which must hold
	style   style
	kind    string // for magic gear of the build: which kind it is for
	extra   bool   // made for a choice about a kind: not a look to edit by itself
	omit    bool   // has a look to edit, but is not written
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
	sections := []section{
		singleItems(s),
		currency(s),
		uniquesGemsQuest(s),
		rares(s),
		plainGear(s),
		everythingElse(s.Theme),
	}
	for _, section := range sections {
		for i, b := range section.blocks {
			section.blocks[i] = s.Changes[b.id].apply(b)
		}
	}
	sections = addChoices(s, sections)
	limitMagic(s, sections)
	return slices.DeleteFunc(sections, func(s section) bool { return len(s.blocks) == 0 })
}

func uniquesGemsQuest(s Settings) section {
	t := s.Theme
	blocks := forBuild(s, LookUniqueBuild, "unique", "Unique", style{
		size: 37, text: text(t, theme.Unique), border: shade(t, 214, 40, 44),
		background: &background{*shade(t, 38, 4, 8), 215},
		sound:      sound{5, 130}, beam: t.GameColor(), icon: icon{0, t.GameColor(), "Star"},
	})
	return section{file: "20-uniques-gems-quest.filter", blocks: append(blocks, block{
		id: LookUnique, comment: "other uniques: jewellery, and gear for other builds",
		when: []string{"Rarity Unique"},
		style: style{
			size: 35, text: text(t, theme.Unique), border: matching(t, theme.Unique, 190, 104, 50),
			background: &background{rgb(24, 14, 10), 205},
			sound:      sound{5, 110}, beam: "Brown", icon: icon{0, "Brown", "Star"},
		},
	}, block{
		id: LookGem, comment: "uncut gems",
		when: []string{"BaseType " + quote("Uncut Skill Gem", "Uncut Support Gem", "Uncut Spirit Gem")},
		style: style{
			size: 30, text: text(t, theme.Gem), border: matching(t, theme.Gem, 62, 104, 100),
			sound: sound{2, 40}, icon: icon{2, "Cyan", "Triangle"},
		},
	}, block{
		id: LookQuest, comment: "quest items",
		when: []string{equals("Class", "Quest Items")},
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
			id: LookRareWeapon, comment: "rare weapons and off-hands for the build",
			when: []string{equals("Class", s.Gear...), "Rarity Rare"},
			style: style{
				size: 33, text: gold, border: shade(t, 214, 40, 44), background: &background{*shade(t, 58, 4, 10), 205},
				sound: sound{16, 75}, beam: t.GameColor() + " Temp", icon: icon{1, t.GameColor(), s.Icon},
			},
		})
	}
	for i, defence := range s.Defences {
		b := block{
			id: LookRareGoal, comment: "rare armour, the goal: " + defence,
			when: append([]string{equals("Class", armourClasses...), "Rarity Rare"}, needs(defence)...),
			style: style{
				size: 32, text: gold, border: shade(t, 180, 34, 38), background: &background{*shade(t, 38, 4, 8), 200},
				sound: sound{11, 55}, icon: icon{1, t.GameColor(), s.Icon},
			},
		}
		if i > 0 {
			b.id, b.comment = LookRareFine, "rare armour, also fine: "+defence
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
			id: LookRareJewellery, comment: "rare jewellery and jewels, any build can use these",
			when: []string{equals("Class", "Rings", "Amulets", "Belts", "Jewels"), "Rarity Rare"},
			style: style{
				size: 30, text: gold, border: shade(t, 132, 38, 40),
				sound: sound{12, 40}, icon: icon{2, t.GameColor(), s.Icon},
			},
		}, block{
			id: LookRare, comment: "other rare gear",
			when:  []string{allGear(), "Rarity Rare"},
			style: style{size: 26, text: faint(t, theme.Rare)},
		}),
	}
}

func plainGear(s Settings) section {
	t := s.Theme
	black := &background{rgb(0, 0, 0), 185}
	useful := rgb(110, 98, 88)
	magic := style{size: 27, text: faint(t, theme.Magic), border: &useful, background: black}
	white := style{size: 27, text: text(t, theme.White), border: &useful}

	blocks := append(forBuild(s, LookMagicBuild, "magic", "Magic", style{
		size: 28, text: text(t, theme.Magic), border: shade(t, 150, 44, 50), background: black,
	}),
		block{id: LookMagicUseful, comment: "magic gear with sockets", when: []string{allGear(), "Rarity Magic", "Sockets > 0"}, style: magic},
		block{id: LookMagicUseful, comment: "magic gear with quality", when: []string{allGear(), "Rarity Magic", "Quality > 0"}, style: magic},
		block{id: LookWhiteUseful, comment: "white gear with sockets", when: []string{allGear(), "Sockets > 0"}, style: white},
		block{id: LookWhiteUseful, comment: "white gear with quality", when: []string{allGear(), "Quality > 0"}, style: white},
	)
	plain := func(id, comment, rarity string, look style) block {
		return block{id: id, comment: comment, hide: s.hides(id),
			when: []string{allGear(), "Rarity " + rarity}, style: look}
	}
	return section{
		file: "40-plain-gear.filter",
		notes: []string{
			"The items for the build come first, so quality or sockets never cost them the accent border.",
			"Sockets and quality have their own rules, because such gear can be scrapped or improved.",
		},
		blocks: append(blocks,
			plain(LookPlainMagic, "plain magic gear for other builds", "Magic", style{size: 28, text: faint(t, theme.Magic), background: black}),
			plain(LookPlainWhite, "plain white gear", "Normal", style{size: 28, text: text(t, theme.White)}),
		),
	}
}

func everythingElse(t theme.Theme) section {
	return section{file: "90-everything-else.filter", blocks: []block{{
		id: LookMagic, comment: "other magic items: flasks, charms, jewellery",
		when:  []string{"Rarity Magic"},
		style: style{size: 28, text: faint(t, theme.Magic), background: &background{rgb(0, 0, 0), 185}},
	}, {
		id: LookOther, comment: "everything without its own rule",
		style: style{size: 28},
	}}}
}

// forBuild gives one look to everything of a rarity that the build can use.
func forBuild(s Settings, id, label, rarity string, look style) []block {
	var blocks []block
	if len(s.Gear) > 0 {
		blocks = append(blocks, block{
			id: id, comment: label + " weapons and off-hands for the build", kind: KindWeapons,
			when: []string{equals("Class", s.Gear...), "Rarity " + rarity}, style: look,
		})
	}
	for _, defence := range s.Defences {
		blocks = append(blocks, block{
			id: id, comment: label + " armour for the build: " + defence, kind: KindArmour,
			when: append([]string{equals("Class", armourClasses...), "Rarity " + rarity}, needs(defence)...), style: look,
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
