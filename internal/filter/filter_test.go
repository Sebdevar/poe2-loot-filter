package filter

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

func load(t *testing.T) (*gamedata.Data, string) {
	t.Helper()
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	sample, err := os.ReadFile("testdata/sample.filter")
	if err != nil {
		t.Fatal(err)
	}
	return data, string(sample)
}

func TestParse(t *testing.T) {
	file := Parse("Show # note\r\n  ItemLevel>=75\r\n  BaseType == \"A # B\" C\r\n")
	if len(file.Problems) != 0 || len(file.Blocks) != 1 {
		t.Fatalf("got %+v", file)
	}
	block := file.Blocks[0]
	level, base := block.Statements[0], block.Statements[1]
	if block.Comment != "note" || level.Operator != ">=" || level.Values[0].Text != "75" {
		t.Errorf("got %+v", block)
	}
	if want := []Value{{"A # B", true}, {"C", false}}; !slices.Equal(base.Values, want) {
		t.Errorf("got %+v, want %+v", base.Values, want)
	}
}

func TestLintSampleIsClean(t *testing.T) {
	data, sample := load(t)
	if problems := Lint(sample, data); len(problems) != 0 {
		t.Errorf("got %v", problems)
	}
}

func TestLint(t *testing.T) {
	data, _ := load(t)
	tests := []struct {
		text  string
		level Level  // empty means no problems at all
		want  string // part of the first message
	}{
		{"Rarity Rare", Error, "before any Show"},
		{"Show\nBaseType \"Oops", Error, "unclosed"},
		{"Show Rarity Rare", Error, "alone on its line"},
		{"Show\nSetFontSize 46", Error, "invalid value"},
		{"Show\nSetTextColor 1 2", Error, "invalid value"},
		{"Show\nSetTextColor 1 2 256", Error, "invalid value"},
		{"Show\nPlayAlertSound 17", Error, "invalid value"},
		{"Show\nPlayAlertSound", Error, "(none)"},
		{"Show\nMinimapIcon 3 Red Star", Error, "invalid value"},
		{"Show\nMinimapIcon 0 Red Blob", Error, "invalid value"},
		{"Show\nPlayEffect Mauve", Error, "invalid value"},
		{"Show\nRarity Epic", Error, "not one of"},
		{"Show\nCorrupted yes", Error, "True or False"},
		{"Show\nItemLevel high", Error, "whole number"},
		{"Show\nItemLevel", Error, "needs a value"},
		{"Show\nSetFontSiz 40", Error, `did you mean "SetFontSize"`},
		{"Show\nClass > \"Bows\"", Error, "cannot use >"},
		{"Show\nClass == \"Shields\"", Error, "no item class"},
		{"Show\nBaseType == \"Crimson Copper\"", Error, `renamed to "Sanguar Resin"`},
		{"Show\nBaseType == \"Exalted Orbb\"", Error, `did you mean "Exalted Orb"`},
		{"Show\nBaseType == \"Bleak Crossbow\"", Warning, "removed"},
		{"Show\nBaseType == \"exalted orb\"", Warning, "letter case"},
		{"Show\nBaseType \"Gold\"", Warning, "use =="},
		{"Show\nClass One Hand Swords", Warning, "quote"},
		{"Show\nDropLevel > 60", Warning, "not confirmed"},
		{"Hide\nShow\nRarity Rare", Warning, "never reached"},
		{"Show\nMinimapIcon -1", "", ""},
		{"Show\nPlayEffect None", "", ""},
		{"Show\nPlayEffect Red Temp", "", ""},
		{"Show\nPlayAlertSound None", "", ""},
		{"Show\nDisableDropSound", "", ""},
		{"Show\nDisableDropSound True", "", ""},
		{"Show\nSockets >= 2", "", ""},
		{"Show\nHasExplicitMod >=1 \"Merciless\"", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			problems := Lint(tt.text, data)
			if tt.level == "" {
				if len(problems) != 0 {
					t.Errorf("got %v, want none", problems)
				}
				return
			}
			if len(problems) == 0 {
				t.Fatal("got no problems")
			}
			if p := problems[0]; p.Level != tt.level || !strings.Contains(p.Message, tt.want) {
				t.Errorf("got %v, want %s containing %q", p, tt.level, tt.want)
			}
		})
	}
}

func TestExplainSample(t *testing.T) {
	data, sample := load(t)
	tests := []struct {
		name   string
		item   Item
		result string
		styles []Style
	}{
		{"first match wins", Item{"BaseType": "Exalted Orb"}, "Show",
			[]Style{{"SetFontSize", "45"}, {"PlayAlertSound", "1 300"}}},
		{"later block decides after Continue", Item{"BaseType": "Rawhide Boots", "Rarity": "Rare", "ItemLevel": "60"}, "Hide",
			[]Style{{"SetBorderColor", "255 255 0"}, {"SetFontSize", "18"}}},
		{"Continue alone keeps its own result", Item{"BaseType": "Rawhide Boots", "Rarity": "Rare", "ItemLevel": "80"}, "Show",
			[]Style{{"SetBorderColor", "255 255 0"}}},
		{"nothing matches", Item{"BaseType": "Warbow"}, "Default", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Explain(sample, tt.item, data)
			if err != nil {
				t.Fatal(err)
			}
			if got.Result() != tt.result || !slices.Equal(got.Styles, tt.styles) {
				t.Errorf("got %s %v, want %s %v", got.Result(), got.Styles, tt.result, tt.styles)
			}
		})
	}
}

func TestExplainConditions(t *testing.T) {
	data, _ := load(t)
	bow := Item{"BaseType": "Warbow", "HasExplicitMod": "Merciless;of Grief"}
	tests := []struct {
		condition string
		want      bool
	}{
		{"Rarity Normal Magic", true},
		{"Rarity != Normal", false},
		{"Rarity != Magic Rare", true},
		{"Rarity >= Magic", false},
		{"Height 4", true},
		{"Height != 1 4", false},
		{`Class != "Bows"`, false},
		{`BaseType "War"`, true},
		{`BaseType == "War"`, false},
		{`HasExplicitMod "Merciless"`, true},
		{`HasExplicitMod >=2 "Merciless" "of Grief"`, true},
		{`HasExplicitMod >=2 "Merciless"`, false},
		{`HasExplicitMod 0 "Runic"`, true},
		{"Corrupted False", true},
		{"StackSize 1", true},
	}
	for _, tt := range tests {
		t.Run(tt.condition, func(t *testing.T) {
			got, err := Explain("Show\n"+tt.condition, bow, data)
			if err != nil {
				t.Fatal(err)
			}
			if matched := len(got.Blocks) == 1; matched != tt.want {
				t.Errorf("got %v, want %v", matched, tt.want)
			}
		})
	}
}

func TestExplainReportsAssumptions(t *testing.T) {
	data, _ := load(t)
	got, err := Explain("Hide\nCorrupted True", Item{"BaseType": "Warbow"}, data)
	if err != nil || !slices.Equal(got.Assumed, []string{"Corrupted"}) {
		t.Errorf("got %v, %v", got.Assumed, err)
	}
}

func TestExplainRejectsBadInput(t *testing.T) {
	data, _ := load(t)
	tests := []struct {
		name string
		text string
		item Item
	}{
		{"unknown item", "Show", Item{"BaseType": "Nope"}},
		{"unknown property", "Show", Item{"BaseType": "Warbow", "Colour": "Red"}},
		{"bad number", "Show", Item{"BaseType": "Warbow", "ItemLevel": "high"}},
		{"bad boolean", "Show", Item{"BaseType": "Warbow", "Corrupted": "true"}},
		{"bad rarity", "Show", Item{"BaseType": "Warbow", "Rarity": "rare"}},
		{"import", "Import \"x.filter\"\nShow", Item{"BaseType": "Warbow"}},
		{"condition without value", "Show\nHasExplicitMod", Item{"BaseType": "Warbow"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Explain(tt.text, tt.item, data); err == nil {
				t.Errorf("got %v, want an error", got)
			}
		})
	}
}

func TestItemFromJSON(t *testing.T) {
	var item Item
	raw := `{"BaseType": "Warbow", "ItemLevel": 75, "Corrupted": true, "HasExplicitMod": ["a", "b"]}`
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{"ItemLevel": "75", "Corrupted": "True", "HasExplicitMod": "a;b"} {
		if item[property] != want {
			t.Errorf("%s: got %q, want %q", property, item[property], want)
		}
	}
}
