package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

const text = `Show # swords
    Class == "Two Hand Swords"
    Rarity Rare
    SetTextColor 1 2 3
Hide # <b>white</b>
    Class == "Two Hand Swords"
    Rarity Normal
`

func TestRender(t *testing.T) {
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	page, err := Render([]Look{{"one", text}, {"two", text}}, "", data)
	if err != nil {
		t.Fatal(err)
	}
	for want, count := range map[string]int{
		"rgba(1, 2, 3, 1.00)": 4, // two looks on two grounds
		"label hidden":        4,
		"&lt;b&gt;white":      4,
		"ZgotmplZ":            0, // html/template refused a style
	} {
		if got := strings.Count(string(page), want); got != count {
			t.Errorf("%q: got %d, want %d", want, got, count)
		}
	}
}

func TestRenderRefusesOtherFilesAsGround(t *testing.T) {
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	notPicture := filepath.Join(t.TempDir(), "x.png")
	if err := os.WriteFile(notPicture, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Render([]Look{{"one", text}}, notPicture, data); err == nil {
		t.Error("accepted")
	}
}

// Two filters for different gear must both show their own rules.
func TestRenderCoversEveryLook(t *testing.T) {
	data, err := gamedata.Load(os.DirFS("../../data"))
	if err != nil {
		t.Fatal(err)
	}
	wands := "Show # wands\n    Class == \"Wands\"\n    Rarity Rare\n    SetTextColor 4 5 6\n"
	page, err := Render([]Look{{"swords", text}, {"wands", wands}}, "", data)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rgba(1, 2, 3, 1.00)", "rgba(4, 5, 6, 1.00)"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("%s is missing", want)
		}
	}
}
