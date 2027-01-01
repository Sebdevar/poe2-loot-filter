package starter

// Character is a class that players can pick, with the gear it usually wears. It is a quick way to
// choose, not a rule: every character can use all gear. So settings do not say which one it was.
type Character struct {
	Name     string   `json:"name"`
	Gear     []string `json:"gear"`
	Defences []string `json:"defences"` // the goal first
}

// Characters are the classes that can be played today. The defences follow the attributes that a
// class starts with. docs/sources.md says where the gear comes from.
var Characters = []Character{
	{"Warrior", []string{"One Hand Maces", "Two Hand Maces", "Tower Shields"}, []string{"armour"}},
	{"Duelist", []string{"One Hand Swords", "Two Hand Swords", "Targes"}, []string{"armour+evasion", "armour", "evasion"}},
	{"Mercenary", []string{"Crossbows"}, []string{"armour+evasion", "armour", "evasion"}},
	{"Ranger", []string{"Bows", "Quivers"}, []string{"evasion"}},
	{"Huntress", []string{"Spears", "Bucklers"}, []string{"evasion"}},
	{"Shadow", []string{"Daggers", "Traps"}, []string{"evasion+energy-shield", "evasion", "energy-shield"}},
	{"Monk", []string{"Quarterstaves"}, []string{"evasion+energy-shield", "evasion", "energy-shield"}},
	{"Witch", []string{"Wands", "Sceptres", "Foci"}, []string{"energy-shield"}},
	{"Sorceress", []string{"Wands", "Staves", "Foci"}, []string{"energy-shield"}},
	{"Druid", []string{"Talismans"}, []string{"armour+energy-shield", "armour", "energy-shield"}},
}
