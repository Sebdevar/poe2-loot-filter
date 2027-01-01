package maker

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func TestRestoreGivesBackEverything(t *testing.T) {
	m, _ := open(t)
	size := 40
	s := m.Options().Start
	s.Name, s.Gear, s.Defences, s.Hide = "frost-witch", []string{"Wands", "Foci"}, []string{"energy-shield"}, starter.HideNothing
	s.Theme.Accent = palette.Color{R: 123, G: 44, B: 191}
	s.Theme.Text["rare"] = palette.Color{R: 255}
	s.Items = map[string]string{"Chaos Orb": starter.LookJackpot, "Gold": starter.TreatOwn}
	s.Changes = map[string]starter.Change{starter.LookRare: {Size: &size}, starter.ItemLook("Gold"): {Size: &size}}
	s.Kinds["Rings"] = starter.KindRule{Show: map[string]bool{starter.Normal: false}, From: 3, To: 80, ItemLevel: 2}
	s.Kinds[starter.KindWeapons] = starter.KindRule{Magic: map[string]int{"Wands": 46}}
	s.Kinds["Life Flasks"] = starter.KindRule{Outgrown: true}
	s.Changes[starter.KindLook("Rings", starter.Rare)] = starter.Change{Size: &size}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.Restore(raw)
	if err != nil || !reflect.DeepEqual(got, s) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestRestoreFillsGaps(t *testing.T) {
	m, _ := open(t)
	for _, saved := range []string{`{}`, `{"gear": null, "defences": null, "theme": {"text": null}, "changes": null, "items": null, "kinds": null}`, `{"kinds": {"Rings": {"from": 0, "show": {}}}}`,
		`{"kinds": {"weapons": {"magic": {"Spears": 0}}}}`} {
		got, err := m.Restore([]byte(saved))
		if err != nil || !reflect.DeepEqual(got, m.Options().Start) {
			t.Errorf("%s: got %+v, %v", saved, got, err)
		}
	}
}

func TestRestoreFollowsPatches(t *testing.T) {
	m, data := open(t)
	var from, to string
	for old, rename := range data.Renamed {
		if _, removed := data.Removed[rename.To]; !removed {
			from, to = old, rename.To
		}
	}
	raw, err := json.Marshal(map[string]any{
		"items":   map[string]string{from: "own", "No Such Orb": "own"},
		"changes": map[string]any{"item:" + from: map[string]int{"size": 40}, "item:No Such Orb": map[string]int{"size": 40}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.Restore(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[to] != "own" || len(got.Changes) != 1 || got.Changes[starter.ItemLook(to)].Size == nil {
		t.Errorf("%s became %s: got %v, %v", from, to, got.Items, got.Changes)
	}
}

func TestRestoreRefusesNonsense(t *testing.T) {
	m, _ := open(t)
	for _, saved := range []string{
		``, `null1`, `[]`, `{"gear": ["Flails"]}`, `{"hide": "all"}`, `{"theme": {"accent": "red;}"}}`,
		`{"changes": {"mud": {}}}`, `{"changes": {"rare": {"size": 900}}}`, `{"items": {"Gold": "eat"}}`,
		`{"icon": "Star\nHide"}`, `{"kinds": {"Hats": {"from": 2}}}`, `{"kinds": {"Rings": {"from": 900}}}`,
		`{"kinds": {"Charms": {"show": {"Rare": true}}}}`, `{"changes": {"kind:Rings:Rare\nHide": {}}}`,
	} {
		if _, err := m.Restore([]byte(saved)); err == nil {
			t.Errorf("%s: accepted", saved)
		}
	}
}
