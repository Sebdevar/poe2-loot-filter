package starter

import "testing"

func TestCharactersGiveWorkingFilters(t *testing.T) {
	data := load(t)
	seen := map[string]bool{}
	for _, character := range Characters {
		if seen[character.Name] {
			t.Errorf("%s is there twice", character.Name)
		}
		seen[character.Name] = true
		s := witch(t)
		s.Gear, s.Defences = character.Gear, character.Defences
		if _, err := Checked(s, data); err != nil {
			t.Errorf("%s: %v", character.Name, err)
		}
	}
}
