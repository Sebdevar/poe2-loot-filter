// Package expect checks that a filter still shows or hides the drops it should.
package expect

import (
	"fmt"

	"github.com/Sebdevar/poe2-loot-filter/internal/filter"
	"github.com/Sebdevar/poe2-loot-filter/internal/gamedata"
)

// The outcomes a case can ask for.
const (
	Show = "Show"
	Hide = "Hide"
)

// Case is one drop and what must happen to it.
type Case struct {
	Item   filter.Item `json:"item"`
	Expect string      `json:"expect"`
}

// Check returns a message for every case that the filter gets wrong.
func Check(cases []Case, text string, data *gamedata.Data) ([]string, error) {
	var failures []string
	file := filter.Parse(text)
	for i, c := range cases {
		if c.Expect != Show && c.Expect != Hide {
			return nil, fmt.Errorf("case %d: expect must be Show or Hide", i+1)
		}
		got, err := file.Explain(c.Item, data)
		if err != nil {
			return nil, fmt.Errorf("case %d: %w", i+1, err)
		}
		outcome, where := Show, "no block matched"
		if got.Result() == Hide {
			outcome = Hide
		}
		if block, ok := got.Decider(); ok {
			where = fmt.Sprintf("line %d", block.Line)
		}
		if outcome != c.Expect {
			failures = append(failures, fmt.Sprintf("case %d, %s: expected %s, got %s (%s)",
				i+1, c.Item["BaseType"], c.Expect, outcome, where))
		}
	}
	return failures, nil
}
