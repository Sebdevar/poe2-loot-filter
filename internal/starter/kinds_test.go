package starter

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

func choose(t *testing.T, s Settings, kind, rarity string, show bool) Settings {
	t.Helper()
	var rarities []string
	if rarity != "" {
		rarities = []string{rarity}
	}
	s, err := s.Choose([]string{kind}, rarities, show)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func result(t *testing.T, s Settings, data *gamedata.Data, item filter.Item) string {
	t.Helper()
	text, err := Text(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := filter.Explain(text, item, data)
	if err != nil {
		t.Fatal(err)
	}
	return got.Result()
}

func TestKindsMatchTheData(t *testing.T) {
	data := load(t)
	for _, kind := range Kinds {
		if !kind.Gear && !slices.Contains(data.Classes, kind.ID) {
			t.Errorf("%s is not a class", kind.ID)
		}
		if !kind.Outgrows {
			continue
		}
		for _, size := range flaskSizes {
			name := size.name + " " + strings.TrimSuffix(kind.ID, "s")
			if item, ok := data.Items[name]; !ok || item.DropLevel != size.level || item.Classes[0] != kind.ID {
				t.Errorf("%s: got %+v, want level %d", name, item, size.level)
			}
		}
	}
}

// Every item of the game's gear must belong to exactly the kind whose rules reach it.
func TestEveryKindReachesItsItems(t *testing.T) {
	t.Parallel()
	data := load(t)
	base := witch(t)
	for _, kind := range Kinds {
		s := choose(t, base, kind.ID, Unique, false)
		text, err := Text(s)
		if err != nil {
			t.Fatal(err)
		}
		file := filter.Parse(text)
		for name, item := range data.Items {
			of, known := s.KindOf(item)
			if !known {
				continue
			}
			got, err := file.Explain(filter.Item{"BaseType": name, "Rarity": Unique}, data)
			if err != nil {
				t.Fatal(err)
			}
			if hidden := got.Result() == "Hide"; hidden != (of.ID == kind.ID) {
				t.Fatalf("hiding unique %s: %s (%s) hidden %v", kind.ID, name, of.ID, hidden)
			}
		}
	}
}

// Whatever a player combines, the filter must load and keep its promises.
func TestRandomChoices(t *testing.T) {
	t.Parallel()
	data := load(t)
	random := rand.New(rand.NewPCG(1, 2))
	coin := func() bool { return random.IntN(2) == 0 }
	for n := range 200 {
		s := witch(t)
		s.Hide = HideLevels[random.IntN(len(HideLevels))]
		if coin() {
			s.Defences = []string{"energy-shield", "evasion", "armour"}[:1+random.IntN(3)]
		}
		if coin() {
			no := false
			look := []string{LookRareFine, LookRareGoal, LookMagicBuild, LookMagic, LookOther, LookUnique, LookWhiteUseful}[random.IntN(7)]
			s.Changes = map[string]Change{look: {Show: &no}}
		}
		if coin() {
			s.Items = map[string]string{"Lesser Life Flask": TreatOwn, "Sapphire Ring": TreatHide}
		}
		s.Kinds = map[string]KindRule{}
		for _, kind := range Kinds {
			rule := KindRule{Show: map[string]bool{}}
			for _, rarity := range kind.Rarities {
				if coin() {
					rule.Show[rarity] = coin()
				}
			}
			if random.IntN(3) == 0 {
				rule.From, rule.To, rule.ItemLevel = random.IntN(60), 60+random.IntN(41), random.IntN(101)
				rule.Outgrown = kind.Outgrows && coin()
			}
			if kind.PerClass && coin() {
				rule.Magic = map[string]int{s.Gear[0]: random.IntN(101), "Bows": 50}
				if coin() {
					rule.Magic[s.Gear[len(s.Gear)-1]] = 1 + random.IntN(100)
				}
			}
			s.Kinds[kind.ID] = rule
		}
		if _, err := Checked(s, data); err != nil {
			t.Fatalf("settings %d: %v\n%+v", n, err, s)
		}
	}
}

func TestChooseAndUndo(t *testing.T) {
	before := witch(t)
	before.Kinds, before.Changes = map[string]KindRule{}, map[string]Change{}
	for _, kind := range Kinds {
		after := choose(t, before, kind.ID, "", false)
		if after.ShowsAny(kind) || !after.Shows(kind, Unique) || len(before.Kinds) > 0 {
			t.Errorf("%s: hiding gave %+v", kind.ID, after.Kinds)
		}
		for _, rarity := range kind.Rarities {
			after = choose(t, after, kind.ID, rarity, before.Shows(kind, rarity))
		}
		if !reflect.DeepEqual(after, before) {
			t.Errorf("%s: undoing left %+v", kind.ID, after.Kinds)
		}
	}
	if _, err := before.Choose([]string{"Hats"}, nil, true); err == nil {
		t.Error("accepted an unknown kind")
	}
}

// A choice about rare armour replaces an older one about a single look of it.
func TestChooseReplacesOlderChoice(t *testing.T) {
	no := false
	s := witch(t)
	s.Defences = []string{"energy-shield", "evasion"}
	s.Changes = map[string]Change{LookRareFine: {Show: &no}}
	kind, _ := kindByID(KindArmour)
	if s = choose(t, s, KindArmour, Rare, true); !s.Shows(kind, Rare) || len(s.Changes) > 0 || len(s.Kinds) > 0 {
		t.Errorf("got %+v, %+v", s.Changes, s.Kinds)
	}
}

// Each class has its own limit, which only counts for plain magic items.
func TestMagicLimits(t *testing.T) {
	data := load(t)
	s := witch(t)
	s.Gear = []string{"Two Hand Swords", "Spears", "Bucklers"}
	s.Kinds = map[string]KindRule{KindWeapons: {Magic: map[string]int{"Two Hand Swords": 46, "Spears": 60, "Bows": 70}}}
	usual := usualItems{s, data}
	for _, hide := range HideLevels {
		s.Hide = hide
		for _, c := range []struct {
			class, rarity string
			level         int
			more          string
			want          string
		}{
			{"Two Hand Swords", Magic, 45, "", "Hide"}, {"Two Hand Swords", Magic, 46, "", "Show"},
			{"Spears", Magic, 59, "", "Hide"}, {"Spears", Magic, 60, "", "Show"}, {"Bucklers", Magic, 1, "", "Show"},
			{"Spears", Magic, 1, "Quality", "Show"}, {"Spears", Magic, 1, "Sockets", "Show"},
			{"Spears", Rare, 1, "", "Show"}, {"Spears", Unique, 1, "", "Show"},
		} {
			item := filter.Item{"BaseType": usual.ofClass(c.class), "Rarity": c.rarity, "ItemLevel": strconv.Itoa(c.level)}
			if c.more != "" {
				item[c.more] = "1"
			}
			if got := result(t, s, data, item); got != c.want {
				t.Errorf("%s, %v: got %s", hide, c, got)
			}
		}
	}
	weapons, _ := kindByID(KindWeapons)
	if got := s.RuleFor(weapons).Magic; len(got) != 2 {
		t.Errorf("limits that matter: %v", got)
	}
	for kind, class := range map[string]string{"Rings": "Rings", KindWeapons: "Helmets"} {
		s.Kinds = map[string]KindRule{kind: {Magic: map[string]int{class: 5}}}
		if s.check() == nil {
			t.Errorf("accepted a limit for %s in %s", class, kind)
		}
	}
}

func TestOutgrownFlasks(t *testing.T) {
	data := load(t)
	s := witch(t)
	s.Kinds = map[string]KindRule{"Life Flasks": {Outgrown: true}}
	for _, c := range []struct {
		base, rarity string
		area         int
		want         string
	}{
		{"Lesser Life Flask", Magic, 13, "Show"}, {"Lesser Life Flask", Magic, 14, "Hide"}, {"Lesser Life Flask", Unique, 80, "Show"},
		{"Transcendent Life Flask", Normal, 69, "Show"}, {"Transcendent Life Flask", Normal, 70, "Hide"},
		{"Ultimate Life Flask", Normal, 100, "Show"}, {"Lesser Mana Flask", Magic, 80, "Show"},
	} {
		item := filter.Item{"BaseType": c.base, "Rarity": c.rarity, "AreaLevel": strconv.Itoa(c.area)}
		if got := result(t, s, data, item); got != c.want {
			t.Errorf("%v: got %s", c, got)
		}
	}
}

// Changing how rare rings look must not touch rare amulets, which share the usual look.
func TestLookOfOneKind(t *testing.T) {
	data := load(t)
	s, size, shared := witch(t), 41, 22
	s.Changes = map[string]Change{KindLook("Rings", Rare): {Size: &size}, LookRareJewellery: {Size: &shared}}
	draw := func(base string) int {
		return label(t, s, filter.Item{"BaseType": base, "Rarity": Rare}, data).Size
	}
	if ring, amulet := draw("Sapphire Ring"), draw("Azure Amulet"); ring != size || amulet != shared {
		t.Errorf("ring %d, amulet %d", ring, amulet)
	}
	if got := Looks(s)[KindLook("Belts", Rare)]; *got.Size != shared {
		t.Errorf("belts have size %d", *got.Size)
	}
}

func TestHiddenInWords(t *testing.T) {
	s := choose(t, choose(t, witch(t), "Rings", Normal, false), KindOtherGear, Normal, true)
	want := []string{"white weapons, armour and rings", "magic gear for other builds"}
	if got := s.Hidden(); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestOutgrownCountsForAllFlasks(t *testing.T) {
	start := witch(t)
	start.Kinds = map[string]KindRule{"Life Flasks": {Outgrown: true, To: 90}} // from an older page
	hidden := start.WithOutgrown(false)
	if !hidden.Kinds["Life Flasks"].Outgrown || !hidden.Kinds["Mana Flasks"].Outgrown || len(hidden.Kinds) != 2 {
		t.Errorf("hidden: %+v", hidden.Kinds)
	}
	shown := hidden.WithOutgrown(true)
	if rule := shown.Kinds["Life Flasks"]; rule.Outgrown || rule.To != 90 || len(shown.Kinds) != 1 {
		t.Errorf("shown: %+v", shown.Kinds)
	}
	if len(start.Kinds) != 1 {
		t.Error("the settings it was given have changed")
	}
}
