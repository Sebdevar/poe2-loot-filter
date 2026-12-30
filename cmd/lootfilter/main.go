// Command lootfilter checks, simulates and builds Path of Exile 2 loot filters.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
	"github.com/Sebdevar/poe2-loot-filter/internal/workspace"
)

const usage = `Usage: lootfilter <command>

  find <word> [-limit n]              search base types by name or class
  lint <file> [-errors]               check a filter; -errors hides warnings
  explain <file> <property=value>...  show which blocks an item hits
  build <name> [-install]             join, check and test filters/<name>/ into dist/
  refresh                             update game data and check the syntax page
`

// errFailed means the command already printed why it failed.
var errFailed = errors.New("failed")

func main() {
	err := run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	if !errors.Is(err, errFailed) {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	os.Exit(1)
}

type app struct {
	root string
	data *gamedata.Data
	out  io.Writer
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, usage)
		return nil
	}
	root, err := workspace.Root()
	if err != nil {
		return err
	}
	command, args := args[0], args[1:]
	if command == "refresh" {
		report, err := gamedata.Refresh(context.Background(), filepath.Join(root, "data"))
		if err == nil {
			fmt.Fprintln(out, strings.Join(report, "\n"))
		}
		return err
	}
	data, err := gamedata.Load(filepath.Join(root, "data"))
	if err != nil {
		return err
	}
	a := app{root: root, data: data, out: out}
	switch command {
	case "find":
		return a.find(args)
	case "lint":
		return a.lint(args)
	case "explain":
		return a.explain(args)
	case "build":
		return a.build(args)
	}
	return fmt.Errorf("unknown command %q\n\n%s", command, usage)
}

// parse reads flags that may come before or after the other arguments.
func parse(flags *flag.FlagSet, args []string, atLeast int) ([]string, error) {
	flags.SetOutput(io.Discard)
	var rest []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		if flags.NArg() == 0 {
			break
		}
		rest = append(rest, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(rest) < atLeast {
		return nil, fmt.Errorf("%s needs more arguments\n\n%s", flags.Name(), usage)
	}
	return rest, nil
}

func (a app) find(args []string) error {
	flags := flag.NewFlagSet("find", flag.ContinueOnError)
	limit := flags.Int("limit", 40, "")
	args, err := parse(flags, args, 1)
	if err != nil {
		return err
	}
	word, count := strings.ToLower(strings.Join(args, " ")), 0
	for _, name := range a.data.ItemNames {
		item := a.data.Items[name]
		classes := strings.Join(item.Classes, ", ")
		if !strings.Contains(strings.ToLower(name), word) && !strings.Contains(strings.ToLower(classes), word) {
			continue
		}
		if count++; count > *limit {
			continue
		}
		removed := ""
		if patch, ok := a.data.Removed[name]; ok {
			removed = "  REMOVED in " + patch
		}
		fmt.Fprintf(a.out, "%s  [%s]  drop level %d  %dx%d%s\n",
			name, classes, item.DropLevel, item.Width, item.Height, removed)
	}
	fmt.Fprintf(a.out, "%d match(es)", count)
	if count > *limit {
		fmt.Fprintf(a.out, ", first %d shown", *limit)
	}
	fmt.Fprintln(a.out)
	if count == 0 {
		return errFailed
	}
	return nil
}

func (a app) lint(args []string) error {
	flags := flag.NewFlagSet("lint", flag.ContinueOnError)
	errorsOnly := flags.Bool("errors", false, "")
	args, err := parse(flags, args, 1)
	if err != nil {
		return err
	}
	text, err := workspace.ReadFilter(args[0])
	if err != nil {
		return err
	}
	problems := filter.Lint(text, a.data)
	a.printProblems(problems, *errorsOnly)
	if filter.HasErrors(problems) {
		return errFailed
	}
	return nil
}

func (a app) printProblems(problems []filter.Problem, errorsOnly bool) {
	failed := 0
	for _, p := range problems {
		if p.Level == filter.Error {
			failed++
		} else if errorsOnly {
			continue
		}
		fmt.Fprintf(a.out, "  line %d: %s: %s\n", p.Line, p.Level, p.Message)
	}
	fmt.Fprintf(a.out, "%d error(s), %d warning(s)\n", failed, len(problems)-failed)
}

func (a app) explain(args []string) error {
	args, err := parse(flag.NewFlagSet("explain", flag.ContinueOnError), args, 2)
	if err != nil {
		return err
	}
	text, err := workspace.ReadFilter(args[0])
	if err != nil {
		return err
	}
	item := filter.Item{}
	for _, property := range args[1:] {
		name, value, ok := strings.Cut(property, "=")
		if !ok {
			return errors.New("properties look like Name=Value, for example AreaLevel=70")
		}
		item[name] = value
	}
	got, err := filter.Explain(text, item, a.data)
	if err != nil {
		return err
	}
	for _, block := range got.Blocks {
		suffix := ""
		if block.Continues() {
			suffix = " (Continue)"
		}
		fmt.Fprintf(a.out, "line %d: %s%s  %s\n", block.Line, block.Kind, suffix, block.Comment)
	}
	fmt.Fprint(a.out, "result: ", got.Result())
	if len(got.Blocks) == 0 {
		fmt.Fprint(a.out, " (no block matched, the game shows it)")
	}
	fmt.Fprintln(a.out)
	for _, style := range got.Styles {
		fmt.Fprintf(a.out, "  %s %s\n", style.Keyword, style.Value)
	}
	if len(got.Assumed) > 0 {
		fmt.Fprintln(a.out, "assumed zero, False or Normal for:", strings.Join(got.Assumed, ", "))
	}
	return nil
}

func (a app) build(args []string) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	install := flags.Bool("install", false, "")
	args, err := parse(flags, args, 1)
	if err != nil {
		return err
	}
	result, err := workspace.Build(filepath.Join(a.root, "filters", args[0]), filepath.Join(a.root, "dist"), a.data)
	if err != nil {
		return err
	}
	a.printProblems(result.Problems, false)
	for _, failure := range result.Failures {
		fmt.Fprintln(a.out, "  expectation failed:", failure)
	}
	if result.Path == "" {
		fmt.Fprintln(a.out, "not built")
		return errFailed
	}
	fmt.Fprintln(a.out, "built", result.Path)
	if !*install {
		return nil
	}
	gameDir, err := workspace.GameDir()
	if err != nil {
		return err
	}
	target, err := workspace.Install(result.Path, gameDir)
	if err == nil {
		fmt.Fprintln(a.out, "installed", target)
	}
	return err
}
