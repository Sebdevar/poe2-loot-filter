package main

import (
	"strings"
	"testing"
)

const sample = "../../internal/filter/testdata/sample.filter"

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		fail bool
	}{
		{"help", nil, "Usage", false},
		{"find with a flag after the word", []string{"find", "exalted", "orb", "--limit", "1"}, "Exalted Orb  [Stackable Currency]", false},
		{"find nothing", []string{"find", "zzz"}, "0 match(es)", true},
		{"lint", []string{"lint", "-errors", sample}, "0 error(s)", false},
		{"lint without a file", []string{"lint"}, "", true},
		{"explain", []string{"explain", sample, "BaseType=Exalted Orb"}, "result: Show\n  SetFontSize 45", false},
		{"explain with a bad property", []string{"explain", sample, "Exalted Orb"}, "", true},
		{"build an unknown filter", []string{"build", "no-such-filter"}, "", true},
		{"new without gear", []string{"new", "no-such-filter"}, "", true},
		{"new with an unknown accent", []string{"new", "no-such-filter", "-gear", "Bows", "-defences", "evasion", "-accent", "mud"}, "", true},
		{"new with an unknown icon", []string{"new", "no-such-filter", "-gear", "Bows", "-defences", "evasion", "-icon", "Skull"}, "", true},
		{"new over an existing filter", []string{"new", "duelist", "-gear", "Bows", "-defences", "evasion"}, "", true},
		{"preview without a filter", []string{"preview"}, "", true},
		{"unknown command", []string{"dance"}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := run(tt.args, &out); (err != nil) != tt.fail {
				t.Errorf("got error %v, want failure: %v", err, tt.fail)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("got %q, want it to contain %q", out.String(), tt.want)
			}
		})
	}
}
