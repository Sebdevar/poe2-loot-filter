package maker

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

func TestReopen(t *testing.T) {
	m, data := open(t)
	size := 40
	s := m.Options().Start
	s.Name, s.Gear, s.Defences, s.Icon = "frost-witch", []string{"Wands"}, []string{"energy-shield"}, "Raindrop"
	s.Items = map[string]string{"Gold": starter.TreatOwn}
	s.Changes = map[string]starter.Change{starter.ItemLook("Gold"): {Size: &size}}
	file, err := m.Download(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range filter.Lint(file.Text, data) {
		t.Errorf("the finished file has a problem: %+v", p)
	}
	for name, test := range map[string]struct {
		text   string
		edited bool
	}{
		"as downloaded":       {file.Text, false},
		"Windows line ends":   {strings.ReplaceAll(file.Text, "\n", "\r\n"), false},
		"no line end":         {strings.TrimSpace(file.Text), false},
		"a changed rule":      {strings.Replace(file.Text, "SetFontSize 40", "SetFontSize 41", 1), true},
		"a rule at the end":   {file.Text + "Show\n    SetFontSize 20\n", true},
		"a rule at the start": {"Show\n    BaseType == \"Gold\"\n" + file.Text, true},
	} {
		got, err := m.Reopen(test.text)
		if err != nil || !reflect.DeepEqual(got.Settings, s) || got.Edited != test.edited {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
}

func TestReopenRefusesOtherFiles(t *testing.T) {
	m, _ := open(t)
	for _, text := range []string{
		"", "Show\n    SetFontSize 40\n", "\n" + settingsMark, "\n" + settingsMark + "abc {", "\n" + settingsMark + `abc {"icon": "Star\nHide"}`,
	} {
		if _, err := m.Reopen(text); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}

func TestReopenThroughCall(t *testing.T) {
	m, _ := open(t)
	raw, err := json.Marshal("Show\n")
	if err != nil {
		t.Fatal(err)
	}
	if message := call(t, m, "reopen", string(raw), nil); !strings.Contains(message, "settings") {
		t.Errorf("got %q", message)
	}
}
