// Package refresh updates the snapshots in data/ after a game patch.
package refresh

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

const exportURL = "https://repoe-fork.github.io/poe2/"

// An export smaller than this is broken, not a real patch.
const (
	minItems = 1000
	minMods  = 500
)

var skippedClasses = map[string]bool{"": true, "Hidden Items": true, "Microtransactions": true}

// The export has no display name for these. Published filters match them as "Skill Gems".
var unnamedClasses = map[string]string{"Meta Skill Gem": "Skill Gems"}

type rawItem struct {
	Name       string                     `json:"name"`
	ItemClass  string                     `json:"item_class"`
	DropLevel  int                        `json:"drop_level"`
	Width      int                        `json:"inventory_width"`
	Height     int                        `json:"inventory_height"`
	Properties map[string]json.RawMessage `json:"properties"`
}

type rawClass struct {
	Name string `json:"name"`
}

type rawMod struct {
	Name           string `json:"name"`
	Domain         string `json:"domain"`
	GenerationType string `json:"generation_type"`
}

// Run updates the snapshots in dir and reports what changed.
// Nothing is written unless every download succeeded.
func Run(ctx context.Context, dir string) ([]string, error) {
	old, err := gamedata.Load(os.DirFS(dir))
	if err != nil {
		return nil, err
	}
	pages, err := fetchAll(ctx, exportURL+"version.txt", exportURL+"base_items.min.json",
		exportURL+"item_classes.min.json", exportURL+"mods.min.json", old.Syntax.Source)
	if err != nil {
		return nil, err
	}

	var rawClasses map[string]rawClass
	var rawMods map[string]rawMod
	rawItems, err := decodeItems(pages[1])
	if err := errors.Join(err, json.Unmarshal(pages[2], &rawClasses), json.Unmarshal(pages[3], &rawMods)); err != nil {
		return nil, fmt.Errorf("reading the export: %w", err)
	}
	items, err := trimItems(rawItems, rawClasses)
	if err != nil {
		return nil, err
	}
	mods := trimMods(rawMods)
	if len(items) < minItems || len(mods) < minMods {
		return nil, errors.New("the export looks incomplete; nothing was changed")
	}
	classes := map[string]bool{}
	for _, item := range items {
		for _, class := range item.Classes {
			classes[class] = true
		}
	}
	version := strings.TrimSpace(string(pages[0]))
	classNames, itemNames := slices.Sorted(maps.Keys(classes)), slices.Sorted(maps.Keys(items))

	err = errors.Join(
		writeMap(filepath.Join(dir, "items.json"), items),
		writeList(filepath.Join(dir, "classes.json"), classNames),
		writeList(filepath.Join(dir, "mods.json"), mods),
		writeMap(filepath.Join(dir, "game.json"), map[string]string{"version": version, "source": exportURL}),
	)
	if err != nil {
		return nil, err
	}

	report := []string{"game data version " + version}
	report = append(report, diff("class", old.Classes, classNames)...)
	report = append(report, diff("base type", old.ItemNames, itemNames)...)
	report = append(report, diff("modifier", old.Mods, mods)...)
	return append(report, compareSyntax(old.Syntax, string(pages[4]))...), nil
}

func compareSyntax(syntax gamedata.Syntax, page string) []string {
	keywords, sha := readSyntaxPage(page)
	known := slices.Concat(syntax.Blocks, slices.Sorted(maps.Keys(syntax.Conditions)), slices.Sorted(maps.Keys(syntax.Actions)))
	report := diff("SYNTAX keyword (update data/syntax.json by hand)", known, keywords)
	if sha != syntax.PageSHA {
		report = append(report, "SYNTAX page text changed: review it, then set page_sha to "+sha)
	}
	return report
}

func fetchAll(ctx context.Context, urls ...string) ([][]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	pages, errs := make([][]byte, len(urls)), make([]error, len(urls))
	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() { pages[i], errs[i] = fetch(ctx, url) })
	}
	wg.Wait()
	return pages, errors.Join(errs...)
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (personal filter tool)")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return io.ReadAll(response.Body)
}

// decodeItems reads the exported items in their original order. The order matters
// when several items share a name, and a map would lose it.
func decodeItems(raw []byte) ([]rawItem, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.Token(); err != nil { // the opening brace
		return nil, err
	}
	var items []rawItem
	for decoder.More() {
		if _, err := decoder.Token(); err != nil { // the item's identifier
			return nil, err
		}
		var item rawItem
		if err := decoder.Decode(&item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// trimItems keeps only what a filter can test, keyed by the name the filter uses.
func trimItems(raw []rawItem, classes map[string]rawClass) (map[string]gamedata.Item, error) {
	items := map[string]gamedata.Item{}
	for _, r := range raw {
		class := classes[r.ItemClass].Name
		if class == "" {
			class = unnamedClasses[r.ItemClass]
		}
		if r.Name == "" || strings.Contains(r.Name, "DNT") || strings.Contains(r.Name, "UNUSED") || skippedClasses[class] {
			continue
		}
		item := gamedata.Item{Classes: []string{class}, DropLevel: r.DropLevel, Width: r.Width, Height: r.Height}
		for key, target := range map[string]*int{
			"armour": &item.Armour, "evasion": &item.Evasion, "energy_shield": &item.EnergyShield, "ward": &item.Ward,
		} {
			value, ok := r.Properties[key]
			if !ok {
				continue
			}
			var defence struct {
				Min int `json:"min"`
			}
			if err := json.Unmarshal(value, &defence); err != nil {
				return nil, fmt.Errorf("%s %s: %w", r.Name, key, err)
			}
			*target = defence.Min
		}
		if old, ok := items[r.Name]; ok {
			item = merge(old, item)
		}
		items[r.Name] = item
	}
	return items, nil
}

// merge combines two items that share a name. A quest item must not hide the real drop.
func merge(first, second gamedata.Item) gamedata.Item {
	if first.Classes[0] == "Quest Items" {
		first, second = second, first
	}
	if first.Classes[0] == second.Classes[0] {
		first.DropLevel = min(first.DropLevel, second.DropLevel)
	}
	for _, class := range second.Classes {
		if !slices.Contains(first.Classes, class) {
			first.Classes = append(first.Classes, class)
		}
	}
	return first
}

func trimMods(raw map[string]rawMod) []string {
	names := map[string]bool{}
	for _, mod := range raw {
		onGear := mod.Domain == "item" || mod.Domain == "desecrated"
		affix := mod.GenerationType == "prefix" || mod.GenerationType == "suffix"
		if mod.Name != "" && onGear && affix {
			names[mod.Name] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}

var (
	pageName = regexp.MustCompile(`item-filter-document-name">\s*([^<]*?)\s*<`)
	letter   = regexp.MustCompile(`^[A-Za-z]`)
	pageTag  = regexp.MustCompile(`<[^>]+>`)
)

// readSyntaxPage returns the keywords on the official page and a fingerprint of its text.
func readSyntaxPage(page string) (keywords []string, sha string) {
	digest := sha256.New()
	for _, chunk := range strings.Split(page, `item-filter-document-body"`)[1:] {
		name := pageName.FindStringSubmatch(chunk)
		if name == nil || !letter.MatchString(name[1]) {
			continue // an operator, not a keyword
		}
		keywords = append(keywords, name[1])
		// The last chunk runs on into the page footer, which is not syntax.
		content := chunk[:max(0, strings.LastIndex(chunk, "</pre>"))]
		digest.Write([]byte(strings.Join(strings.Fields(pageTag.ReplaceAllString(content, " ")), " ")))
	}
	return keywords, hex.EncodeToString(digest.Sum(nil))[:16]
}

func diff(label string, old, updated []string) []string {
	before, after := map[string]bool{}, map[string]bool{}
	for _, name := range old {
		before[name] = true
	}
	for _, name := range updated {
		after[name] = true
	}
	added, removed := maps.Clone(after), maps.Clone(before)
	maps.DeleteFunc(added, func(name string, _ bool) bool { return before[name] })
	maps.DeleteFunc(removed, func(name string, _ bool) bool { return after[name] })
	var report []string
	for _, name := range slices.Sorted(maps.Keys(added)) {
		report = append(report, fmt.Sprintf("+ %s: %s", label, name))
	}
	for _, name := range slices.Sorted(maps.Keys(removed)) {
		report = append(report, fmt.Sprintf("- %s: %s", label, name))
	}
	return report
}

// The writers put one entry on each line, so patch diffs stay readable.

func writeMap[V any](path string, values map[string]V) error {
	var entries []string
	for _, key := range slices.Sorted(maps.Keys(values)) {
		name, err := encode(key)
		if err != nil {
			return err
		}
		value, err := encode(values[key])
		if err != nil {
			return err
		}
		entries = append(entries, name+": "+value)
	}
	return writeLines(path, "{", entries, "}")
}

func writeList(path string, values []string) error {
	var entries []string
	for _, value := range values {
		entry, err := encode(value)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	return writeLines(path, "[", entries, "]")
}

func writeLines(path, open string, entries []string, end string) error {
	return os.WriteFile(path, []byte(open+"\n "+strings.Join(entries, ",\n ")+"\n"+end+"\n"), 0o644)
}

func encode(value any) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)
	return strings.TrimSpace(out.String()), err
}
