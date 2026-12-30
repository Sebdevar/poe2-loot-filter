package look

import (
	"encoding/json"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
)

func TestOf(t *testing.T) {
	got := Of([]filter.Style{
		{Keyword: "SetFontSize", Value: "40"}, {Keyword: "SetTextColor", Value: "1 2 3"},
		{Keyword: "SetBackgroundColor", Value: "4 5 6 0"}, {Keyword: "PlayEffect", Value: "Red Temp"},
	}, "Rare", "Bows")
	if got.Size != 40 || got.Text != solid(1, 2, 3) || got.Background.Alpha != 0 || got.Beam != "Red" {
		t.Errorf("got %+v", got)
	}
	if got.Border.Alpha != 0 {
		t.Error("drew a border nobody asked for")
	}
	if Of(nil, "Rare", "") == Of(nil, "Magic", "") {
		t.Error("rarities look the same by default")
	}
}

func TestPaintAsJSON(t *testing.T) {
	raw, err := json.Marshal(solid(1, 2, 3))
	if err != nil || string(raw) != `"rgba(1, 2, 3, 1.00)"` {
		t.Errorf("got %s, %v", raw, err)
	}
}
