package gamedata

import (
	"os"
	"slices"
	"testing"
)

func load(t *testing.T) *Data {
	t.Helper()
	data, err := Load(os.DirFS("../../data"))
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

func TestFindStartsWithTheClosestName(t *testing.T) {
	data := &Data{
		ItemNames: []string{"Auric Gold", "Gold", "Gold Amulet", "Gold Ring", "Iron Ring"},
		Items: map[string]Item{
			"Auric Gold": {Classes: []string{"Currency"}}, "Gold": {Classes: []string{"Currency"}},
			"Gold Amulet": {Classes: []string{"Amulets"}}, "Gold Ring": {Classes: []string{"Rings"}}, "Iron Ring": {Classes: []string{"Rings"}},
		},
	}
	for text, want := range map[string][]string{
		"GOLD":     {"Gold", "Gold Amulet", "Gold Ring", "Auric Gold"},
		"iron":     {"Iron Ring"},
		"currency": {"Auric Gold", "Gold"},
		"mud":      nil,
	} {
		if got := data.Find(text); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}
