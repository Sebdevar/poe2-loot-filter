package maker

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/palette"
	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

// Restore turns saved or shared settings into complete ones that are safe to use.
// They can be from an older version of the page, or from a link that anyone wrote.
func (m Maker) Restore(saved []byte) (starter.Settings, error) {
	s := m.Options().Start // whatever is missing keeps its default
	if err := json.Unmarshal(saved, &s); err != nil {
		return starter.Settings{}, fmt.Errorf("reading the settings: %w", err)
	}
	fill(&s)
	m.updateItems(&s)
	if _, err := starter.Text(s); err != nil {
		return starter.Settings{}, err
	}
	return s, nil
}

// fill replaces every explicit null, so the page can rely on lists and maps,
// and leaves out rules that say nothing.
func fill(s *starter.Settings) {
	if s.Gear == nil {
		s.Gear = []string{}
	}
	if s.Defences == nil {
		s.Defences = []string{}
	}
	if s.Theme.Text == nil {
		s.Theme.Text = map[string]palette.Color{}
	}
	if s.Changes == nil {
		s.Changes = map[string]starter.Change{}
	}
	if s.Items == nil {
		s.Items = map[string]string{}
	}
	if s.Kinds == nil {
		s.Kinds = map[string]starter.KindRule{}
	}
	for id, rule := range s.Kinds {
		maps.DeleteFunc(rule.Magic, func(_ string, level int) bool { return level == 0 })
		if len(rule.Magic) == 0 {
			rule.Magic = nil
		}
		s.Kinds[id] = rule
	}
	maps.DeleteFunc(s.Kinds, func(_ string, rule starter.KindRule) bool { return len(rule.Show) == 0 && !rule.HasLevels() })
}

// updateItems follows items that a patch renamed, and forgets those that are gone.
// Losing one rule is better than refusing all of the player's settings.
func (m Maker) updateItems(s *starter.Settings) {
	items, changes := map[string]string{}, map[string]starter.Change{}
	for name, treatment := range s.Items {
		if current, ok := m.currentName(name); ok {
			items[current] = treatment
		}
	}
	for look, change := range s.Changes {
		if name, single := strings.CutPrefix(look, "item:"); single {
			current, _ := m.currentName(name)
			look = starter.ItemLook(current)
			if treatment := items[current]; treatment != starter.TreatOwn && treatment != starter.TreatHide {
				continue
			}
		}
		changes[look] = change
	}
	s.Items, s.Changes = items, changes
}

func (m Maker) currentName(name string) (string, bool) {
	if renamed, ok := m.data.Renamed[name]; ok {
		name = renamed.To
	}
	_, exists := m.data.Items[name]
	_, removed := m.data.Removed[name]
	return name, exists && !removed
}
