package filter

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

var (
	colours    = strings.Fields("Red Green Blue Brown White Yellow Cyan Grey Orange Pink Purple")
	rarities   = strings.Fields("Normal Magic Rare Unique") // in order of rarity
	influences = strings.Fields("Shaper Elder Crusader Hunter Redeemer Warlord None")

	socketPattern = regexp.MustCompile(`^\d*[RGBADW]*$`)
)

// Shapes are the minimap icons the game offers.
var Shapes = strings.Fields("Circle Diamond Hexagon Square Star Triangle Cross Moon Raindrop Kite Pentagon UpsideDownHouse")

type linter struct {
	data        *gamedata.Data
	problems    []Problem
	unconfirmed map[string]bool // conditions already warned about
}

// Lint checks a filter against the official syntax and the current game data.
func Lint(text string, data *gamedata.Data) []Problem {
	file := Parse(text)
	l := &linter{data: data, problems: file.Problems, unconfirmed: map[string]bool{}}
	catchAll := 0
	for _, block := range file.Blocks {
		if catchAll != 0 {
			l.warn(block.Line, "never reached: line %d already matches every item", catchAll)
			catchAll = 0
		}
		if block.Kind == "Minimal" {
			l.fail(block.Line, "Minimal only works in Ruthless filters")
		}
		conditions := 0
		for _, statement := range block.Statements {
			if l.statement(statement) {
				conditions++
			}
		}
		if conditions == 0 && !block.Continues() {
			catchAll = block.Line
		}
	}
	slices.SortStableFunc(l.problems, func(a, b Problem) int { return cmp.Compare(a.Line, b.Line) })
	return l.problems
}

// HasErrors reports whether any problem is more than a warning.
func HasErrors(problems []Problem) bool {
	return slices.ContainsFunc(problems, func(p Problem) bool { return p.Level == Error })
}

func (l *linter) fail(line int, format string, args ...any) {
	l.problems = append(l.problems, Problem{line, Error, fmt.Sprintf(format, args...)})
}

func (l *linter) warn(line int, format string, args ...any) {
	l.problems = append(l.problems, Problem{line, Warning, fmt.Sprintf(format, args...)})
}

// statement checks one line and reports whether it is a condition.
func (l *linter) statement(s Statement) bool {
	syntax := l.data.Syntax
	if condition, ok := syntax.Conditions[s.Keyword]; ok {
		if condition.PoE2 == gamedata.Unconfirmed && !l.unconfirmed[s.Keyword] {
			l.unconfirmed[s.Keyword] = true
			l.warn(s.Line, "%s is documented but not confirmed to work in PoE2", s.Keyword)
		}
		l.condition(s, condition.Type)
		return true
	}
	if action, ok := syntax.Actions[s.Keyword]; ok {
		if s.Operator != "" || !validAction(action.Type, s.texts()) {
			value := strings.TrimSpace(s.Operator + " " + strings.Join(s.texts(), " "))
			l.fail(s.Line, "%s: invalid value: %s", s.Keyword, cmp.Or(value, "(none)"))
		}
		return false
	}
	if s.Keyword != "Continue" {
		var known []string
		for keyword := range syntax.Conditions {
			known = append(known, keyword)
		}
		for keyword := range syntax.Actions {
			known = append(known, keyword)
		}
		l.fail(s.Line, "unknown keyword %s%s", s.Keyword, suggest(s.Keyword, known))
	}
	return false
}

func (l *linter) condition(s Statement, kind gamedata.ValueType) {
	texts := s.texts()
	if len(texts) == 0 {
		l.fail(s.Line, "%s needs a value", s.Keyword)
		return
	}
	switch kind {
	case gamedata.Number:
		for _, text := range texts {
			if _, ok := number(text); !ok {
				l.fail(s.Line, "%s needs a whole number, got %s", s.Keyword, text)
			}
		}
	case gamedata.Bool:
		if len(texts) != 1 || !isBool(texts[0]) {
			l.fail(s.Line, "%s takes True or False", s.Keyword)
		}
	case gamedata.Rarity:
		l.oneOf(s, rarities)
	case gamedata.Influence:
		l.oneOf(s, influences)
	case gamedata.Sockets:
		for _, text := range texts {
			if !socketPattern.MatchString(text) {
				l.fail(s.Line, "%s: cannot read %s", s.Keyword, text)
			}
		}
	case gamedata.Mods:
		l.mods(s, texts)
	case gamedata.Class:
		l.names(s, "item class", l.data.Classes)
	case gamedata.BaseType:
		l.names(s, "base type", l.data.ItemNames)
	}
}

func (l *linter) oneOf(s Statement, allowed []string) {
	for _, text := range s.texts() {
		if !slices.Contains(allowed, text) {
			l.fail(s.Line, "%s: %s is not one of %s", s.Keyword, text, strings.Join(allowed, ", "))
		}
	}
}

func (l *linter) mods(s Statement, names []string) {
	if _, counted := number(names[0]); counted {
		names = names[1:]
	} else if s.Operator != "" && s.Operator != "=" && s.Operator != "==" {
		l.fail(s.Line, "%s %s needs a number before the names", s.Keyword, s.Operator)
	}
	if s.Keyword != "HasExplicitMod" {
		return
	}
	for _, name := range names {
		if !slices.ContainsFunc(l.data.Mods, func(mod string) bool { return strings.Contains(mod, name) }) {
			l.warn(s.Line, "no known modifier matches %q%s", name, suggest(name, l.data.Mods))
		}
	}
}

func (l *linter) names(s Statement, label string, pool []string) {
	if strings.ContainsAny(s.Operator, "<>") {
		l.fail(s.Line, "%s cannot use %s", s.Keyword, s.Operator)
	}
	quoted := slices.ContainsFunc(s.Values, func(v Value) bool { return v.Quoted })
	if len(s.Values) > 1 && !quoted {
		l.warn(s.Line, "%s: unquoted words are separate values; quote multi-word names", s.Keyword)
	}
	for _, name := range s.texts() {
		l.name(s, name, label, pool)
	}
}

func (l *linter) name(s Statement, name, label string, pool []string) {
	item := label == "base type"
	if item && l.data.Extra[name] {
		return
	}
	exact := s.Operator == "=="
	known := false
	var others []string // further names a partial match also catches
	for _, candidate := range pool {
		if candidate == name {
			known = true
		} else if !exact && strings.Contains(candidate, name) {
			others = append(others, candidate)
		}
	}
	if !known && item {
		if rename, ok := l.data.Renamed[name]; ok {
			l.fail(s.Line, "%q was renamed to %q in %s", name, rename.To, rename.Patch)
			return
		}
	}
	if !known && len(others) == 0 {
		sameName := func(candidate string) bool { return strings.EqualFold(candidate, name) }
		if i := slices.IndexFunc(pool, sameName); i >= 0 {
			l.warn(s.Line, "%q is spelled %q in the game data (letter case)", name, pool[i])
		} else {
			l.fail(s.Line, "no %s matches %q%s", label, name, suggest(name, pool))
		}
		return
	}
	if patch, ok := l.data.Removed[name]; ok && item {
		l.warn(s.Line, "%q was removed from drops in %s", name, patch)
	} else if known && len(others) > 0 {
		l.warn(s.Line, "%q also matches %d other %s(s) such as %q; use == for only this one",
			name, len(others), label, others[0])
	}
}

func validAction(kind gamedata.ValueType, values []string) bool {
	count := len(values)
	disabled := count == 1 && values[0] == "None"
	switch kind {
	case gamedata.Flag: // a value is undocumented, but real filters use it
		return count == 0 || count == 1 && isBool(values[0])
	case gamedata.Font:
		return count == 1 && between(values, 1, 45)
	case gamedata.Color:
		return (count == 3 || count == 4) && between(values, 0, 255)
	case gamedata.Sound:
		return disabled || (count == 1 || count == 2) && between(values[:1], 1, 16) && between(values[1:], 0, 300)
	case gamedata.File:
		return (count == 1 || count == 2) && between(values[1:], 0, 300)
	case gamedata.Icon:
		return count == 1 && values[0] == "-1" || count == 3 && between(values[:1], 0, 2) &&
			slices.Contains(colours, values[1]) && slices.Contains(Shapes, values[2])
	case gamedata.Beam:
		return disabled || count > 0 && count < 3 && slices.Contains(colours, values[0]) &&
			(count == 1 || values[1] == "Temp")
	}
	return false
}

func number(text string) (int, bool) {
	n, err := strconv.Atoi(text)
	return n, err == nil && !strings.HasPrefix(text, "+")
}

func isBool(text string) bool { return text == "True" || text == "False" }

func between(values []string, low, high int) bool {
	return !slices.ContainsFunc(values, func(text string) bool {
		n, ok := number(text)
		return !ok || n < low || n > high
	})
}

// suggest returns a "did you mean" hint when a candidate is close to name.
func suggest(name string, candidates []string) string {
	best, bestDistance := "", len([]rune(name))/4+1
	for _, candidate := range candidates {
		distance := editDistance(name, candidate)
		if distance < bestDistance || distance == bestDistance && best != "" && candidate < best {
			best, bestDistance = candidate, distance
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf(" (did you mean %q?)", best)
}

// editDistance is the Levenshtein distance: the number of single letter changes between a and b.
func editDistance(a, b string) int {
	from, to := []rune(a), []rune(b)
	row := make([]int, len(to)+1)
	for j := range row {
		row[j] = j
	}
	for i, r := range from {
		diagonal := row[0]
		row[0] = i + 1
		for j, other := range to {
			change := diagonal
			if r != other {
				change++
			}
			diagonal = row[j+1]
			row[j+1] = min(change, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(to)]
}
