package maker

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	snapshots "github.com/Sebdevar/poe2-loot-filter/data"
	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func open(t *testing.T) (Maker, *gamedata.Data) {
	t.Helper()
	data, err := gamedata.Load(snapshots.Files)
	if err != nil {
		t.Fatal(err)
	}
	return New(data), data
}

func call(t *testing.T, m Maker, name, settings string, value any) string {
	t.Helper()
	var answer struct {
		Value json.RawMessage
		Error string
	}
	if err := json.Unmarshal([]byte(m.Call(name, settings)), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Error == "" {
		if err := json.Unmarshal(answer.Value, value); err != nil {
			t.Fatal(err)
		}
	}
	return answer.Error
}

// The page sends back the settings it was given, so they must survive the trip.
func TestFromOptionsToDownload(t *testing.T) {
	m, data := open(t)
	var options map[string]any
	if message := call(t, m, "options", "", &options); message != "" {
		t.Fatal(message)
	}
	settings := options["start"].(map[string]any)
	send := func() string {
		raw, err := json.Marshal(settings)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}

	var preview struct {
		Drops   []struct{ Group string }
		Missing string
	}
	if message := call(t, m, "preview", send(), &preview); message != "" || preview.Missing == "" || len(preview.Drops) == 0 {
		t.Errorf("nothing chosen yet: %q, %+v", message, preview)
	}
	var file File
	if message := call(t, m, "download", send(), &file); !strings.Contains(message, "choose at least one weapon") {
		t.Errorf("downloading too early: got %q", message)
	}

	settings["gear"], settings["defences"] = []string{"Bows"}, []string{"evasion"}
	settings["theme"] = map[string]any{"accent": "#7b2cbf", "text": map[string]string{"rare": "#ff9ad5"}}
	if message := call(t, m, "preview", send(), &preview); message != "" || preview.Missing != "" {
		t.Errorf("complete settings: %q, %q", message, preview.Missing)
	}
	if message := call(t, m, "download", send(), &file); message != "" {
		t.Fatal(message)
	}
	if file.Name != "my-filter.filter" || !strings.Contains(file.Text, "SetTextColor 255 154 213") {
		t.Errorf("got %s without the chosen colour", file.Name)
	}
	if problems := filter.Lint(file.Text, data); len(problems) > 0 {
		t.Errorf("problems: %v", problems)
	}
}

func TestChangingOneLook(t *testing.T) {
	m, _ := open(t)
	s := m.Options().Start
	s.Gear, s.Defences = []string{"Bows"}, []string{"evasion"}
	before, err := m.Preview(s)
	if err != nil {
		t.Fatal(err)
	}
	for id, look := range before.Looks {
		if look.Changed || len(look.Warnings) > 0 || look.Title == "" {
			t.Errorf("%s: a default look has %+v", id, look)
		}
	}
	dark, hide := palette.Color{R: 30}, false
	s.Changes[starter.LookRare] = starter.Change{Text: &dark}
	s.Changes[starter.LookQuest] = starter.Change{Show: &hide}
	after, err := m.Preview(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{starter.LookRare, starter.LookQuest} {
		if look := after.Looks[id]; !look.Changed || len(look.Warnings) != 1 {
			t.Errorf("%s: got %+v", id, look)
		}
	}
	if !strings.Contains(after.Summary, "quest items") {
		t.Errorf("got %q", after.Summary)
	}
}

func TestSearch(t *testing.T) {
	m, data := open(t)
	var found []Found
	if message := call(t, m, "search", `"exalted"`, &found); message != "" || len(found) == 0 || found[0].Class == "" {
		t.Errorf("got %v, %q", found, message)
	}
	if got := m.Search(" "); len(got) > 0 {
		t.Errorf("an empty search found %d items", len(got))
	}
	for _, item := range m.Search("e") {
		if _, removed := data.Removed[item.Name]; removed || strings.Contains(item.Name, `"`) {
			t.Errorf("%s cannot drop or be named", item.Name)
		}
	}
}

func TestSearchStartsWithTheClosestName(t *testing.T) {
	m, _ := open(t)
	for text, want := range map[string][]string{
		"gold":     {"Gold", "Gold Amulet", "Gold Circlet"},
		" GOLD ":   {"Gold", "Gold Amulet", "Gold Circlet"},
		"exalted ": {"Exalted Orb", "Exalted Shard", "Crusader's Exalted Orb"},
	} {
		got := m.Search(text)
		for i, name := range want {
			if i >= len(got) || got[i].Name != name {
				t.Errorf("%q: got %v, want it to start with %q", text, got, want)
				break
			}
		}
	}
}

func TestImproved(t *testing.T) {
	m, _ := open(t)
	no := starter.Change{Show: new(bool)}
	const (
		reason = " weapons and armour with sockets or quality still show, because you can scrap or improve them."
		levels = " The levels you chose can still hide some."
	)
	for name, test := range map[string]struct {
		change func(*starter.Settings)
		want   string
	}{
		"both": {func(*starter.Settings) {}, "White and magic" + reason},
		"white only": {func(s *starter.Settings) { s.Changes[starter.LookMagicUseful] = no },
			"White" + reason + " Magic ones are hidden. But magic weapons and armour for your build still show."},
		"magic only": {func(s *starter.Settings) { s.Changes[starter.LookWhiteUseful] = no },
			"Magic" + reason + " White ones are hidden."},
		"neither": {func(s *starter.Settings) {
			s.Changes[starter.LookMagicUseful], s.Changes[starter.LookWhiteUseful] = no, no
			*s, _ = s.Choose([]string{starter.KindWeapons, starter.KindArmour}, []string{starter.Magic}, false)
		}, "White and magic weapons and armour with sockets or quality are hidden."},
		"neither, without a build": {func(s *starter.Settings) {
			s.Gear, s.Defences = nil, nil
			s.Changes[starter.LookMagicUseful], s.Changes[starter.LookWhiteUseful] = no, no
		}, "White and magic weapons and armour with sockets or quality are hidden."},
		"neither, but armour": {func(s *starter.Settings) {
			s.Changes[starter.LookMagicUseful], s.Changes[starter.LookWhiteUseful] = no, no
			*s, _ = s.Choose([]string{starter.KindWeapons}, []string{starter.Magic}, false)
		}, "White and magic weapons and armour with sockets or quality are hidden. But magic armour for your build still show."},
		"magic for the build hidden": {func(s *starter.Settings) { s.Changes[starter.LookMagicBuild] = no },
			"White and magic" + reason + " But magic weapons and armour for your build are hidden."},
		"with an area level": {func(s *starter.Settings) { s.Kinds[starter.KindArmour] = starter.KindRule{From: 60} },
			"White and magic" + reason + levels},
		"levels of rings": {func(s *starter.Settings) { s.Kinds["Rings"] = starter.KindRule{From: 60} }, "White and magic" + reason},
		"limit for magic bows": {func(s *starter.Settings) {
			s.Kinds[starter.KindWeapons] = starter.KindRule{Magic: map[string]int{"Bows": 60}}
		}, "White and magic" + reason},
	} {
		s := ready(m)
		test.change(&s)
		got := preview(t, m, s).Improved
		if got.Text != test.want {
			t.Errorf("%s: got %q", name, got.Text)
		}
		if want := []Choice{
			{starter.LookMagicUseful, "Magic gear with sockets or quality"}, {starter.LookWhiteUseful, "White gear with sockets or quality"},
		}; !slices.Equal(got.Looks, want) {
			t.Errorf("%s: got looks %v", name, got.Looks)
		}
	}
}

// The preview must show where every item went that the player treats differently, next to the usual example.
func TestChangedItemsInThePreview(t *testing.T) {
	m, _ := open(t)
	type place struct{ Name, Group, Look string }
	const currency, more, single = "Currency", "Other items", "Single items"
	for name, test := range map[string]struct {
		items map[string]string
		want  []place
	}{
		"nothing changed": {nil, []place{
			{"Divine Orb", currency, starter.LookJackpot}, {"Chaos Orb", currency, starter.LookValuable},
			{"Exalted Orb", currency, starter.LookCrafting}, {"Scroll of Wisdom", more, starter.LookOther}, {"Gold", more, starter.LookOther},
		}},
		"moved up": {map[string]string{"Exalted Orb": starter.LookJackpot}, []place{
			{"Divine Orb", currency, starter.LookJackpot}, {"Exalted Orb", currency, starter.LookJackpot},
			{"Greater Exalted Orb", currency, starter.LookCrafting},
		}},
		"gold moved":      {map[string]string{"Gold": starter.LookValuable}, []place{{"Gold", currency, starter.LookValuable}}},
		"gold hidden":     {map[string]string{"Gold": starter.TreatHide}, []place{{"Gold", single, starter.ItemLook("Gold")}}},
		"nothing special": {map[string]string{"Divine Orb": starter.TreatNormal}, []place{{"Divine Orb", more, starter.LookOther}}},
		"gear moved":      {map[string]string{"Iron Ring": starter.LookJackpot}, []place{{"Iron Ring", currency, starter.LookJackpot}}},
		"two moved": {map[string]string{"Gold": starter.LookJackpot, "Chaos Orb": starter.LookJackpot}, []place{
			{"Divine Orb", currency, starter.LookJackpot}, {"Gold", currency, starter.LookJackpot}, {"Chaos Orb", currency, starter.LookJackpot},
			{"Greater Chaos Orb", currency, starter.LookValuable},
		}},
	} {
		s := ready(m)
		s.Items = test.items
		drops := preview(t, m, s).Drops
		for _, want := range test.want {
			var got []place
			for _, drop := range drops {
				if drop.Name == want.Name {
					got = append(got, place{drop.Name, drop.Group, drop.Look})
				}
			}
			if !slices.Equal(got, []place{want}) {
				t.Errorf("%s: got %v, want only %v", name, got, want)
			}
		}
	}
}

// When only moved items are left in a group, one of them is the example, and appears once.
func TestGroupOfOnlyMovedItems(t *testing.T) {
	m, _ := open(t)
	s := ready(m)
	for _, name := range preview(t, m, s).Looks[starter.LookJackpot].Items {
		s.Items[name] = starter.TreatHide
	}
	s.Items["Gold"] = starter.LookJackpot
	var jackpots []string
	for _, drop := range preview(t, m, s).Drops {
		if drop.Look == starter.LookJackpot {
			jackpots = append(jackpots, drop.Name)
		}
	}
	if !slices.Equal(jackpots, []string{"Gold"}) {
		t.Errorf("got %v", jackpots)
	}
}

func TestSingleItemsInThePreview(t *testing.T) {
	m, _ := open(t)
	s := m.Options().Start
	s.Items = map[string]string{"Chaos Orb": starter.LookJackpot, "Gold": starter.TreatHide}
	got, err := m.Preview(s)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got.Looks[starter.LookJackpot].Items, "Chaos Orb") || got.Treatments["Chaos Orb"] != starter.LookJackpot {
		t.Error("the moved orb is not in its new group")
	}
	if !slices.Equal(got.Changed, []string{"Chaos Orb", "Gold"}) || !strings.Contains(got.Summary, "Gold") {
		t.Errorf("got %v, %q", got.Changed, got.Summary)
	}
}

func TestCallRefusesNonsense(t *testing.T) {
	m, _ := open(t)
	for name, settings := range map[string]string{
		"preview": `{"hide": "all"}`, "download": `not json`, "explode": `{}`,
	} {
		if message := call(t, m, name, settings, new(any)); message == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A bad file name has nothing to do with the build, so the page must not ask for one.
func TestWhatIsMissing(t *testing.T) {
	m, _ := open(t)
	complete := ready(m)
	noBuild, badName := complete, complete
	noBuild.Gear = []string{}
	badName.Name = "Bow"
	for _, c := range []struct {
		name             string
		settings         starter.Settings
		missing, problem bool
	}{
		{"complete", complete, false, false},
		{"no weapon", noBuild, true, true},
		{"bad name", badName, false, true},
	} {
		got := preview(t, m, c.settings)
		if (got.Missing != "") != c.missing || (got.Problem != "") != c.problem {
			t.Errorf("%s: missing %q, problem %q", c.name, got.Missing, got.Problem)
		}
	}
}

// Only a drop that stands for itself offers a rule of its own.
func TestDropsThatStandForThemselves(t *testing.T) {
	m, _ := open(t)
	want := map[string]string{"Gold": "Gold", "Divine Orb": "Divine Orb", "Iron Ring": ""}
	for _, drop := range preview(t, m, ready(m)).Drops {
		if item, ok := want[drop.Name]; ok {
			if drop.Item != item {
				t.Errorf("%s: item %q, want %q", drop.Name, drop.Item, item)
			}
			delete(want, drop.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("not in the preview: %v", want)
	}
}

// Magic gear for the build has its own rule, so hiding gear with sockets cannot hide all of it.
func TestSummaryOfPartlyHiddenGear(t *testing.T) {
	m, _ := open(t)
	s, hide := ready(m), false
	s.Changes = map[string]starter.Change{starter.LookMagicUseful: {Show: &hide}}
	if got := preview(t, m, s).Summary; !strings.Contains(got, "most magic gear with sockets or quality") {
		t.Error(got)
	}
}

func TestUsualTreatments(t *testing.T) {
	m, _ := open(t)
	options := m.Options()
	if got := options.Usual["Exalted Orb"]; got != starter.LookCrafting {
		t.Errorf("Exalted Orb: %q", got)
	}
	for _, rarity := range options.Rarities {
		if rarity.Levels == (rarity.ID == starter.Unique) {
			t.Errorf("%s: levels %v", rarity.ID, rarity.Levels)
		}
	}
}
