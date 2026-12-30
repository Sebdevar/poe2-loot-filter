package maker

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Sebdevar/poe2-loot-filter/internal/starter"
)

// The last line of a finished filter is a comment with a fingerprint of the rules and the settings that made them.
const settingsMark = "# Settings for the filter maker, please leave this line alone: "

// Reopened is a finished filter, ready to change.
type Reopened struct {
	Settings starter.Settings `json:"settings"`
	Edited   bool             `json:"edited"` // someone changed the rules by hand, which the settings do not know
}

func withSettings(rules string, s starter.Settings) (string, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s\n%s%s %s\n", rules, settingsMark, fingerprint(rules), raw), nil
}

// Reopen reads the settings from a filter that Download made.
func (m Maker) Reopen(text string) (Reopened, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	at := strings.LastIndex(text, "\n"+settingsMark)
	if at < 0 {
		return Reopened{}, errors.New("it does not contain its settings. Only filters downloaded from this page do, since it can open them")
	}
	line, after, _ := strings.Cut(text[at+1+len(settingsMark):], "\n")
	mark, raw, _ := strings.Cut(line, " ")
	settings, err := m.Restore([]byte(raw))
	if err != nil {
		return Reopened{}, err
	}
	return Reopened{settings, mark != fingerprint(text[:at]) || strings.TrimSpace(after) != ""}, nil
}

// fingerprint ignores space at the ends of the text, which editors like to change.
func fingerprint(rules string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(rules))))[:16]
}
