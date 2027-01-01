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
	if message := call(t, m, "preview", `{"settings": `+send()+`}`, &preview); message != "" || preview.Missing == "" || len(preview.Drops) == 0 {
		t.Errorf("nothing chosen yet: %q, %+v", message, preview)
	}
	var file File
	if message := call(t, m, "download", send(), &file); !strings.Contains(message, "choose at least one weapon") {
		t.Errorf("downloading too early: got %q", message)
	}

	settings["gear"], settings["defences"] = []string{"Bows"}, []string{"evasion"}
	settings["theme"] = map[string]any{"accent": "#7b2cbf", "text": map[string]string{"rare": "#ff9ad5"}}
	if message := call(t, m, "preview", `{"settings": `+send()+`}`, &preview); message != "" || preview.Missing != "" {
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
	before, err := m.Preview(PreviewRequest{s, 65})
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
	after, err := m.Preview(PreviewRequest{s, 65})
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

func TestSingleItemsInThePreview(t *testing.T) {
	m, _ := open(t)
	s := m.Options().Start
	s.Items = map[string]string{"Chaos Orb": starter.LookJackpot, "Gold": starter.TreatHide}
	got, err := m.Preview(PreviewRequest{s, 65})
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
		"preview": `{"settings": {"hide": "all"}}`, "download": `not json`, "explode": `{}`,
	} {
		if message := call(t, m, name, settings, new(any)); message == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}
