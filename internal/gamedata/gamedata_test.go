package gamedata

import (
	"os"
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
