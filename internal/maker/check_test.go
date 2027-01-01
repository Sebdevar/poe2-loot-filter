package maker

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func TestCheck(t *testing.T) {
	m, _ := open(t)
	s := m.Options().Start
	s.Gear, s.Defences = []string{"Bows"}, []string{"evasion"}
	s.Items = map[string]string{"Gold": starter.TreatHide, "Chaos Orb": starter.LookJackpot}
	for name, test := range map[string]struct {
		text, look string
		hidden     bool
	}{
		"for the build":   {"Rarity: Rare\nTest Name\nObliterator Bow\n--------\nItem Level: 81", starter.LookRareWeapon, false},
		"off the build":   {"Rarity: Magic\nVolatile Wand of Tests\n--------\nItem Level: 9", starter.LookPlainMagic, true},
		"with a socket":   {"Rarity: Magic\nVolatile Wand of Tests\n--------\nSockets: S", starter.LookMagicUseful, false},
		"hidden item":     {"Rarity: Currency\nGold", starter.ItemLook("Gold"), true},
		"moved item":      {"Rarity: Currency\nChaos Orb", starter.LookJackpot, false},
		"nothing special": {"Rarity: Currency\nScroll of Wisdom", starter.LookOther, false},
	} {
		got, err := m.Check(CheckRequest{s, test.text, 65})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got.Drop.Look != test.look || got.Drop.Hidden != test.hidden || got.Rule == "" || got.Item == "" {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

// Every typical drop must be put down to the look that the preview says it has.
func TestCheckNamesTheRightLook(t *testing.T) {
	m, data := open(t)
	s := m.Options().Start
	s.Gear, s.Defences = []string{"Bows", "Quivers"}, []string{"evasion", "armour+evasion"}
	s.Items = map[string]string{"Gold": starter.TreatOwn}
	s.Kinds = map[string]starter.KindRule{
		"Rings": {Show: map[string]bool{starter.Magic: false}}, "Belts": {From: 70}, starter.KindArmour: {To: 20},
		starter.KindWeapons: {Show: map[string]bool{starter.Normal: true, starter.Magic: false}},
	}
	for _, sample := range starter.Samples(s, data) {
		item := sample.Item
		rarity := item["Rarity"]
		if rarity == "" {
			rarity = "Currency"
		}
		text := "Rarity: " + rarity + "\n" + item["BaseType"] + "\n--------\nQuality: +" + item["Quality"] + "%\n--------\n"
		if item["Sockets"] != "" {
			text += "Sockets: S\n"
		}
		got, err := m.Check(CheckRequest{s, text, 65})
		if err != nil || got.Drop.Look != editable(sample.Look, sample.Kind, item["Rarity"]) || got.Drop.Kind != sample.Kind {
			t.Errorf("%s %s: got %+v, %v", sample.Look, sample.Kind, got.Drop, err)
		}
	}
}

func TestCheckThroughCall(t *testing.T) {
	m, _ := open(t)
	raw, err := json.Marshal(CheckRequest{m.Options().Start, "Rarity: Rare\nSuperior Volatile Wand\n--------\nQuality: +9%\n--------\nUnidentified", 65})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Drop  struct{ Name string }
		Facts string
	}
	if message := call(t, m, "check", string(raw), &got); message != "" {
		t.Fatal(message)
	}
	if got.Drop.Name != "Superior Volatile Wand" || got.Facts != "Wands, rare, 9% quality, unidentified." {
		t.Errorf("got %+v", got)
	}
	if message := call(t, m, "check", `{"settings": {}, "text": "hello"}`, nil); !strings.Contains(message, "Ctrl+C") {
		t.Errorf("got %q", message)
	}
}
