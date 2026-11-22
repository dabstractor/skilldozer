// Package ui renders the human-readable catalog for --list and --search.
package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/dabstractor/skilldozer/internal/discover"
)

// PrintList emits one labeled record per skill, in caller-supplied order.
// Leave line wrapping to the terminal, so long tags don't narrow descriptions.
func PrintList(w io.Writer, skills []discover.Skill, useColor bool) {
	paint := func(code, text string) string {
		if useColor {
			return code + text + "\x1b[0m"
		}
		return text
	}
	for i, s := range skills {
		if i > 0 {
			fmt.Fprint(w, "\n\n")
		}
		name := s.Name
		if name == "" {
			name = "(none)"
		}
		desc := strings.Join(strings.Fields(s.Description), " ")
		if !s.HasFM || desc == "" {
			desc = "(missing)"
		}
		fmt.Fprintln(w, paint("\x1b[1m", "TAG:"), paint("\x1b[36m", s.RelTag))
		fmt.Fprintln(w, paint("\x1b[1m", "NAME:"), name)
		fmt.Fprintln(w, paint("\x1b[1m", "DESCRIPTION:"), desc)
	}
}
