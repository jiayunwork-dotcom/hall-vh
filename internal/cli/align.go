package cli

import (
	"fmt"
	"strings"
)

// kvRow is one "key: value" line of a report.
type kvRow struct {
	key   string
	value string
}

// renderKV renders a set of key/value rows into a right-aligned block:
//
//	carrier type: electron (n-type)
//	Hall voltage VH: -62.4 mV
//
// The keys are padded so the colons line up, which keeps the reports
// readable when a user runs several samples back to back.
func renderKV(rows []kvRow) string {
	max := 0
	for _, r := range rows {
		if len(r.key) > max {
			max = len(r.key)
		}
	}
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "%s:%s %s\n", r.key, strings.Repeat(" ", max-len(r.key)), r.value)
	}
	return b.String()
}

// noteLines renders informational notes one per line, each prefixed
// with "note: ".
func noteLines(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	var b strings.Builder
	for _, n := range notes {
		fmt.Fprintf(&b, "note: %s\n", n)
	}
	return b.String()
}

// headerLines renders a key/value block followed by a blank line,
// used to start every report.
func headerLines(rows []kvRow) string {
	return renderKV(rows) + "\n"
}
