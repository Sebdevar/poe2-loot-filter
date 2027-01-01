package filter

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// Item is a dropped item: condition names and their values.
// Several modifiers are separated by semicolons.
type Item map[string]string

// UnmarshalJSON accepts strings, numbers, booleans and lists as values.
func (item *Item) UnmarshalJSON(raw []byte) error {
	var values map[string]any
	if err := json.Unmarshal(raw, &values); err != nil {
		return err
	}
	*item = Item{}
	for property, value := range values {
		switch v := value.(type) {
		case string:
			(*item)[property] = v
		case float64:
			(*item)[property] = strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			(*item)[property] = map[bool]string{true: "True", false: "False"}[v]
		case []any:
			parts := make([]string, len(v))
			for i, part := range v {
				parts[i] = fmt.Sprint(part)
			}
			(*item)[property] = strings.Join(parts, ";")
		default:
			return fmt.Errorf("%s: unsupported value", property)
		}
	}
	return nil
}

// Style is one action applied to an item.
type Style struct {
	Keyword string
	Value   string
}

// Explanation is the simulated outcome for one item.
type Explanation struct {
	Blocks  []Block  // every block that matched, in order
	Styles  []Style  // the final look
	Assumed []string // conditions the item gave no value for
}

// Result is Show or Hide, or Default when no block matched.
func (e Explanation) Result() string {
	if block, ok := e.Decider(); ok {
		return block.Kind
	}
	return "Default"
}

// Decider is the block that had the last word, if any matched.
func (e Explanation) Decider() (Block, bool) {
	if len(e.Blocks) == 0 {
		return Block{}, false
	}
	return e.Blocks[len(e.Blocks)-1], true
}

// Explain simulates which blocks an item hits. It approximates the game, it is not the game.
func Explain(text string, item Item, data *gamedata.Data) (Explanation, error) {
	return Parse(text).Explain(item, data)
}

// Explain is the function of the same name, for trying many items without reading the text again.
func (file File) Explain(item Item, data *gamedata.Data) (Explanation, error) {
	if len(file.Imports) > 0 {
		return Explanation{}, errors.New("explain does not follow Import; build one file instead")
	}
	item, err := complete(item, data)
	if err != nil {
		return Explanation{}, err
	}
	var result Explanation
	assumed := map[string]bool{}
	for _, block := range file.Blocks {
		matched, err := matchBlock(block, item, data, assumed)
		if err != nil {
			return Explanation{}, err
		}
		if !matched {
			continue
		}
		result.Blocks = append(result.Blocks, block)
		for _, s := range block.Styles(data) {
			result.style(s.Keyword, s.Value)
		}
		if !block.Continues() {
			break
		}
	}
	result.Assumed = slices.Sorted(maps.Keys(assumed))
	return result, nil
}

// Styles are the actions of one block.
func (b Block) Styles(data *gamedata.Data) []Style {
	var styles []Style
	for _, s := range b.Statements {
		if _, ok := data.Syntax.Actions[s.Keyword]; ok {
			styles = append(styles, Style{s.Keyword, strings.Join(s.texts(), " ")})
		}
	}
	return styles
}

func (e *Explanation) style(keyword, value string) {
	i := slices.IndexFunc(e.Styles, func(s Style) bool { return s.Keyword == keyword })
	if i >= 0 {
		e.Styles[i].Value = value
		return
	}
	e.Styles = append(e.Styles, Style{keyword, value})
}

// complete checks the item and fills in what its base type implies.
func complete(item Item, data *gamedata.Data) (Item, error) {
	for property, value := range item {
		condition, ok := data.Syntax.Conditions[property]
		if !ok {
			return nil, fmt.Errorf("unknown item property: %s", property)
		}
		valid := true
		switch condition.Type {
		case gamedata.Number, gamedata.Sockets:
			_, valid = number(value)
		case gamedata.Bool:
			valid = isBool(value)
		case gamedata.Rarity:
			valid = slices.Contains(rarities, value)
		}
		if !valid {
			return nil, fmt.Errorf("invalid item property: %s=%s", property, value)
		}
	}
	base, ok := data.Items[item["BaseType"]]
	if !ok {
		return nil, fmt.Errorf("unknown BaseType: %q", item["BaseType"])
	}
	full := Item{
		"Class":            base.Classes[0],
		"StackSize":        "1",
		"DropLevel":        strconv.Itoa(base.DropLevel),
		"Width":            strconv.Itoa(base.Width),
		"Height":           strconv.Itoa(base.Height),
		"BaseArmour":       strconv.Itoa(base.Armour),
		"BaseEvasion":      strconv.Itoa(base.Evasion),
		"BaseEnergyShield": strconv.Itoa(base.EnergyShield),
		"BaseWard":         strconv.Itoa(base.Ward),
	}
	maps.Copy(full, item)
	return full, nil
}

func matchBlock(block Block, item Item, data *gamedata.Data, assumed map[string]bool) (bool, error) {
	for _, s := range block.Statements {
		condition, ok := data.Syntax.Conditions[s.Keyword]
		if !ok {
			continue
		}
		if len(s.Values) == 0 {
			return false, fmt.Errorf("line %d: %s needs a value", s.Line, s.Keyword)
		}
		if _, ok := item[s.Keyword]; !ok {
			assumed[s.Keyword] = true
		}
		matched, err := matchCondition(s, condition.Type, item[s.Keyword])
		if err != nil {
			return false, fmt.Errorf("line %d: %w", s.Line, err)
		}
		if !matched {
			return false, nil
		}
	}
	return true, nil
}

// matchCondition compares one condition with the item's value. An empty value means not given.
func matchCondition(s Statement, kind gamedata.ValueType, have string) (bool, error) {
	values := s.texts()
	negated := strings.HasPrefix(s.Operator, "!")
	switch kind {
	case gamedata.Mods:
		return matchMods(s.Operator, values, have), nil
	case gamedata.Bool:
		return (cmp.Or(have, "False") == values[0]) != negated, nil
	case gamedata.Class, gamedata.BaseType, gamedata.Text, gamedata.Influence:
		hit := slices.ContainsFunc(values, func(value string) bool {
			if s.Operator == "==" {
				return have == value
			}
			return strings.Contains(have, value)
		})
		return hit != negated, nil
	}

	rank := number
	if kind == gamedata.Rarity {
		have = cmp.Or(have, rarities[0])
		rank = func(text string) (int, bool) {
			i := slices.Index(rarities, text)
			return i, i >= 0
		}
	}
	level, _ := rank(cmp.Or(have, "0"))
	matched := negated // != must hold for every value, the others for any
	for _, value := range values {
		wanted, ok := rank(value)
		if !ok {
			return false, fmt.Errorf("explain does not support %s %s", s.Keyword, strings.Join(values, " "))
		}
		if compare(level, s.Operator, wanted) != negated {
			matched = !negated
		}
	}
	return matched, nil
}

// matchMods counts how many of the item's modifiers match one of the names.
func matchMods(operator string, names []string, have string) bool {
	need, counted := number(names[0])
	if counted {
		names = names[1:]
	}
	count := 0
	for _, mod := range strings.Split(have, ";") {
		if mod != "" && slices.ContainsFunc(names, func(name string) bool { return strings.Contains(mod, name) }) {
			count++
		}
	}
	if counted {
		return compare(count, operator, need)
	}
	return count >= 1
}

func compare(a int, operator string, b int) bool {
	switch operator {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	case "!", "!=":
		return a != b
	}
	return a == b
}
