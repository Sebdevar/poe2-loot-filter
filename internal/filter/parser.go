// Package filter parses, checks and simulates Path of Exile 2 loot filters.
package filter

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Level says how serious a Problem is.
type Level string

// Problem levels.
const (
	Error   Level = "error"
	Warning Level = "warning"
)

// Problem is something wrong on one line of a filter.
type Problem struct {
	Line    int
	Level   Level
	Message string
}

// Value is one argument of a statement.
type Value struct {
	Text   string
	Quoted bool
}

// Statement is one line inside a block.
type Statement struct {
	Keyword  string
	Operator string
	Values   []Value
	Line     int
}

func (s Statement) texts() []string {
	texts := make([]string, len(s.Values))
	for i, value := range s.Values {
		texts[i] = value.Text
	}
	return texts
}

// Block is a Show, Hide or Minimal with its statements.
type Block struct {
	Kind       string
	Line       int
	Comment    string
	Statements []Statement
}

// Continues reports whether matching goes on after this block.
func (b Block) Continues() bool {
	return slices.ContainsFunc(b.Statements, func(s Statement) bool { return s.Keyword == "Continue" })
}

// File is a parsed filter.
type File struct {
	Blocks   []Block
	Imports  []Statement
	Problems []Problem
}

var (
	keywordPattern  = regexp.MustCompile(`^\s*([^\s"<>=!]+)`)
	operatorPattern = regexp.MustCompile(`^\s*(>=|<=|==|!=|=|!|<|>)?`)
	valuePattern    = regexp.MustCompile(`"([^"]*)"|[^\s"]+`)
)

// Parse reads filter text. It knows the grammar, not what the keywords mean.
func Parse(text string) File {
	var file File
	report := func(line int, format string, args ...any) {
		file.Problems = append(file.Problems, Problem{line, Error, fmt.Sprintf(format, args...)})
	}
	for i, raw := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line := i + 1
		code, comment := splitComment(raw)
		if strings.TrimSpace(code) == "" {
			continue
		}
		if strings.Count(code, `"`)%2 != 0 {
			report(line, "unclosed quote")
			continue
		}
		statement, ok := parseStatement(code, line)
		switch {
		case !ok:
			report(line, "cannot read line: %s", strings.TrimSpace(code))
		case statement.Keyword == "Show" || statement.Keyword == "Hide" || statement.Keyword == "Minimal":
			file.Blocks = append(file.Blocks, Block{Kind: statement.Keyword, Line: line, Comment: comment})
			if len(statement.Values) > 0 {
				report(line, "%s must be alone on its line", statement.Keyword)
			}
		case statement.Keyword == "Import":
			file.Imports = append(file.Imports, statement)
		case len(file.Blocks) == 0:
			report(line, "%s appears before any Show or Hide", statement.Keyword)
		default:
			block := &file.Blocks[len(file.Blocks)-1]
			block.Statements = append(block.Statements, statement)
		}
	}
	return file
}

func parseStatement(code string, line int) (Statement, bool) {
	keyword := keywordPattern.FindStringSubmatch(code)
	if keyword == nil {
		return Statement{}, false
	}
	rest := code[len(keyword[0]):]
	operator := operatorPattern.FindStringSubmatch(rest)
	statement := Statement{Keyword: keyword[1], Operator: operator[1], Line: line}
	for _, match := range valuePattern.FindAllStringSubmatch(rest[len(operator[0]):], -1) {
		if strings.HasPrefix(match[0], `"`) {
			statement.Values = append(statement.Values, Value{Text: match[1], Quoted: true})
		} else {
			statement.Values = append(statement.Values, Value{Text: match[0]})
		}
	}
	return statement, true
}

// splitComment splits at the first # that is not inside quotes.
func splitComment(line string) (code, comment string) {
	quoted := false
	for i, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
		case r == '#' && !quoted:
			return line[:i], strings.TrimSpace(line[i+1:])
		}
	}
	return line, ""
}
