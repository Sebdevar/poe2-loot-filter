package gamedata

import (
	"slices"
	"testing"
)

func load(t *testing.T) *Data {
	t.Helper()
	data, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRenamesPointToRealItems(t *testing.T) {
	data := load(t)
	if len(data.Renamed) == 0 {
		t.Fatal("no renames loaded")
	}
	for from, rename := range data.Renamed {
		if _, ok := data.Items[rename.To]; !ok {
			t.Errorf("%s became %s in %s, which is not in the data", from, rename.To, rename.Patch)
		}
	}
}

func TestClassesInTheSnapshot(t *testing.T) {
	data := load(t)
	for name, want := range map[string]string{
		"Sanguar Resin":    "Stackable Currency", // also a quest item
		"Projected Mirage": "Skill Gems",         // its class has no name in the export
	} {
		item, ok := data.Items[name]
		if !ok || item.Classes[0] != want {
			t.Errorf("%s: got %v, want %s first", name, item.Classes, want)
		}
	}
}

func TestTrimItems(t *testing.T) {
	raw, err := decodeItems([]byte(`{
		"a": {"name": "Resin", "item_class": "Quest", "drop_level": 1},
		"b": {"name": "Resin", "item_class": "Currency", "drop_level": 9},
		"c": {"name": "Resin", "item_class": "Currency", "drop_level": 5},
		"d": {"name": "[DNT] Secret", "item_class": "Currency"},
		"e": {"name": "Boots", "item_class": "Boots", "inventory_width": 2, "properties": {"armour": {"min": 7, "max": 9}, "range": 3}},
		"f": {"name": "Unknown", "item_class": "Nameless"},
		"z": {"name": "Twin", "item_class": "Boots"},
		"y": {"name": "Twin", "item_class": "Currency"}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	items, err := trimItems(raw, map[string]rawClass{
		"Quest": {"Quest Items"}, "Currency": {"Stackable Currency"}, "Boots": {"Boots"}, "Nameless": {""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := sortedKeys(items); !slices.Equal(got, []string{"Boots", "Resin", "Twin"}) {
		t.Errorf("got %v", got)
	}
	resin, boots := items["Resin"], items["Boots"]
	if !slices.Equal(resin.Classes, []string{"Stackable Currency", "Quest Items"}) || resin.DropLevel != 5 {
		t.Errorf("got %+v", resin)
	}
	if twin := items["Twin"]; twin.Classes[0] != "Boots" {
		t.Errorf("export order was lost: got %+v", twin)
	}
	if boots.Armour != 7 || boots.Width != 2 {
		t.Errorf("got %+v", boots)
	}
}

func TestReadSyntaxPage(t *testing.T) {
	page := func(example, footer string) string {
		return `<div class="item-filter-document-body"><div class="item-filter-document-name">&gt;= </div></div>` +
			`<h3>Conditions</h3><div class="item-filter-document-name">Name </div>` +
			`<div class="item-filter-document-body"><div class="corner-ribbon">PoE2-only </div>` +
			`<div class="item-filter-document-name">Thing </div><pre>` + example + `</pre></div>` + footer
	}
	keywords, sha := readSyntaxPage(page("Thing 1", "footer"))
	if !slices.Equal(keywords, []string{"Thing"}) {
		t.Errorf("got %v", keywords)
	}
	if _, other := readSyntaxPage(page("Thing 1", "another footer")); other != sha {
		t.Error("the page footer changed the fingerprint")
	}
	if _, other := readSyntaxPage(page("Thing 2", "footer")); other == sha {
		t.Error("changed text kept the same fingerprint")
	}
}

func TestDiff(t *testing.T) {
	got := diff("item", []string{"a", "b"}, []string{"b", "c"})
	if want := []string{"+ item: c", "- item: a"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
