package maker

import (
	"fmt"
	"maps"
	"strconv"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/look"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

// span is a range of levels where the filter treats an item the same way.
type span struct {
	from, to int
	got      filter.Explanation
}

// drops shows what happens to a sample: once if its level makes no difference, or else
// once for each range of levels, so the player sees both when it shows and when it is hidden.
func (m Maker) drops(s starter.Settings, file filter.File, sample starter.Sample, looks map[string]Look) ([]Drop, error) {
	base := sample.Item["BaseType"]
	kind, ofKind := s.KindOf(m.data.Items[base])
	item := ""
	if !ofKind {
		item = base
	}
	rule := s.RuleFor(kind)
	spans, err := m.spans(file, sample.Item, rule.Steps())
	if err != nil {
		return nil, err
	}
	name, rarity := base, sample.Item["Rarity"]
	if sample.Item["Quality"] != "" {
		name = "Superior " + name // as the game does
	}
	edits := editable(sample.Look, sample.Kind, rarity)
	var drops []Drop
	for _, span := range spans {
		caption := sample.Caption
		if len(spans) > 1 {
			caption += ", " + span.words(rule)
		}
		label := look.Of(span.got.Styles, rarity, m.data.Items[base].Classes[0])
		if usual, ok := looks[edits]; ok && span.hidden() {
			label = ifShown(usual.Values)
		}
		drops = append(drops, Drop{
			Look: edits, Kind: sample.Kind, Rarity: rarity,
			Name: name, Item: item, Group: sample.Group, Caption: caption, Hidden: span.hidden(), Label: label,
		})
	}
	return drops, nil
}

// ifShown is how a hidden drop would look. The filter does not say, because hidden drops need no
// look. In the preview it keeps its size this way, so that hiding one does not move the others.
func ifShown(c starter.Change) look.Label {
	return look.Label{
		Size: *c.Size, Text: look.Paint{Color: *c.Text, Alpha: 255}, Border: look.Paint{Color: *c.Border, Alpha: 255},
		Background: look.Paint{Color: *c.Background, Alpha: uint8(*c.Solid * 255 / 100)},
	}
}

// spans asks the filter itself, so the preview cannot disagree with it.
func (m Maker) spans(file filter.File, item filter.Item, steps []int) ([]span, error) {
	var spans []span
	for i, from := range steps {
		next := span{from: from, to: starter.Levels.Max}
		if i+1 < len(steps) {
			next.to = steps[i+1] - 1
		}
		placed, level := maps.Clone(item), strconv.Itoa(from)
		placed["AreaLevel"], placed["ItemLevel"] = level, level // items drop with about the level of the area
		var err error
		if next.got, err = file.Explain(placed, m.data); err != nil {
			return nil, err
		}
		if last := len(spans) - 1; last >= 0 && spans[last].hidden() == next.hidden() {
			spans[last].to = next.to
			continue
		}
		spans = append(spans, next)
	}
	return spans, nil
}

func (s span) hidden() bool { return s.got.Result() == "Hide" }

// words say which levels these are, like "from area level 70".
func (s span) words(rule starter.KindRule) string {
	level := "level" // of both
	switch {
	case !rule.UsesItem():
		level = "area level"
	case !rule.UsesArea():
		level = "item level"
	}
	switch {
	case s.from == s.to:
		return fmt.Sprintf("only %s %d", level, s.from)
	case s.from == starter.Levels.Min:
		return fmt.Sprintf("up to %s %d", level, s.to)
	case s.to == starter.Levels.Max:
		return fmt.Sprintf("from %s %d", level, s.from)
	}
	return fmt.Sprintf("%s %d to %d", level, s.from, s.to)
}
