package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dabstractor/skilldozer/internal/discover"
)

func TestPrintListRecords(t *testing.T) {
	skills := []discover.Skill{
		{RelTag: "z/été", HasFM: true, Description: " A folded description long enough\n to exceed the old forty-column cell. "},
		{RelTag: "b", Name: "Beta", Description: "no frontmatter"},
		{RelTag: "a", Name: "Alpha", HasFM: true, Description: " \n"},
	}
	var buf bytes.Buffer
	PrintList(&buf, skills, false)
	want := "TAG: z/été\nNAME: (none)\nDESCRIPTION: A folded description long enough to exceed the old forty-column cell.\n\n\nTAG: b\nNAME: Beta\nDESCRIPTION: (missing)\n\n\nTAG: a\nNAME: Alpha\nDESCRIPTION: (missing)\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	buf.Reset()
	PrintList(&buf, skills, true)
	plain := strings.NewReplacer("\x1b[1m", "", "\x1b[36m", "", "\x1b[0m", "").Replace(buf.String())
	if plain == buf.String() || plain != want {
		t.Fatalf("unexpected color output: %q", buf.String())
	}
	buf.Reset()
	PrintList(&buf, nil, true)
	if buf.Len() != 0 {
		t.Fatalf("empty catalog: %q", buf.String())
	}
}
