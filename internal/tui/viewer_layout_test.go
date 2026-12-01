package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pkm/internal/gitlab"

	"github.com/charmbracelet/lipgloss"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// layoutProbeNote is longer than the pane and carries rows glamour cannot
// word-wrap (a hyphen-free URL, a long compound word) inside the first
// screenful, plus code and a done task (#40).
func layoutProbeNote() string {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "Line %d short text.\n\n", i)
		switch i {
		case 2:
			b.WriteString("See https://example.com/" + strings.Repeat("averyveryverylongpathsegment/", 6) + "end for details.\n\n")
		case 4:
			b.WriteString("Prefix " + strings.Repeat("Donaudampfschifffahrt", 8) + " suffix\n\n")
		case 6:
			b.WriteString("```\nshort\na longer code line with more characters in it\n```\n\n")
		case 8:
			b.WriteString("- [x] done task ✅ 2026-07-10 --> result\n\n")
		}
	}
	return b.String()
}

// TestViewerRenderKeepsFrameWithUnbreakableRows guards #40: the viewer's
// output must be exactly width x height, whatever the note's rows look like.
// Before the fix a hyphen-free URL row was re-wrapped by the final lipgloss
// Width() and the pane grew taller than its frame (34 rows instead of 30).
func TestViewerRenderKeepsFrameWithUnbreakableRows(t *testing.T) {
	n := note("1", "Probe")
	n.Body = layoutProbeNote()
	for _, w := range []int{40, 60, 100} {
		m := newViewer().withNote(n).preRender(w, nil)
		for _, scroll := range []int{0, 5} {
			m.scrollOff = scroll
			for _, focused := range []bool{true, false} {
				rows := strings.Split(m.render(w, 30, focused), "\n")
				if len(rows) != 30 {
					t.Errorf("w=%d scroll=%d focused=%v: %d rows, want 30", w, scroll, focused, len(rows))
				}
				for i, r := range rows {
					if got := xansi.StringWidth(r); got != w {
						t.Errorf("w=%d scroll=%d focused=%v row %d: width %d, want %d", w, scroll, focused, i, got, w)
						break
					}
				}
			}
		}
	}
}

// TestViewerRenderedRowsFitContentWidth: preRender itself must not leave rows
// wider than the content area, so cursor, link and checkbox row maps refer to
// the rows that are actually drawn (#40).
func TestViewerRenderedRowsFitContentWidth(t *testing.T) {
	n := note("1", "Probe")
	n.Body = layoutProbeNote()
	for _, w := range []int{40, 60, 100} {
		m := newViewer().withNote(n).preRender(w, nil)
		for i, r := range strings.Split(m.rendered, "\n") {
			if got := xansi.StringWidth(r); got > w-2 {
				t.Errorf("w=%d rendered row %d: width %d > content width %d: %q", w, i, got, w-2, xansi.Strip(r))
			}
		}
	}
}

var sgrRe = regexp.MustCompile("\x1b\\[([0-9;]*)m")

// defaultBgCells counts printed cells that would show the terminal's own
// background, by replaying SGR background state over the row.
func defaultBgCells(row string) int {
	bgSet := false
	count := 0
	for len(row) > 0 {
		loc := sgrRe.FindStringSubmatchIndex(row)
		text := row
		if loc != nil {
			text = row[:loc[0]]
		}
		if !bgSet {
			count += xansi.StringWidth(text)
		}
		if loc == nil {
			break
		}
		params := strings.Split(row[loc[2]:loc[3]], ";")
		for i := 0; i < len(params); i++ {
			switch p, _ := strconv.Atoi(params[i]); {
			case params[i] == "" || p == 0 || p == 49:
				bgSet = false
			case p == 7:
				bgSet = true // reverse video (cursor) paints its own background
			case p == 48:
				bgSet = true
				if i+1 < len(params) && params[i+1] == "5" {
					i += 2
				} else if i+1 < len(params) && params[i+1] == "2" {
					i += 4
				}
			case p == 38:
				if i+1 < len(params) && params[i+1] == "5" {
					i += 2
				} else if i+1 < len(params) && params[i+1] == "2" {
					i += 4
				}
			}
		}
		row = row[loc[1]:]
	}
	return count
}

// TestViewerPaintsThemeBackgroundEverywhere guards #40 (owner decision
// 2026-12-01): every cell of the viewer carries the theme background, so no
// ragged block of terminal background follows the line lengths.
func TestViewerPaintsThemeBackgroundEverywhere(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(prev)

	n := note("1", "Probe")
	n.Body = layoutProbeNote()
	m := newViewer().withNote(n).preRender(100, nil)
	for _, focused := range []bool{true, false} {
		for i, r := range strings.Split(m.render(100, 30, focused), "\n") {
			if c := defaultBgCells(r); c > 0 {
				t.Errorf("focused=%v row %d: %d cells on the terminal background: %q", focused, i, c, xansi.Strip(r))
			}
		}
	}
}

// TestIssueDetailKeepsFrame: the GitLab issue detail view renders Markdown
// through the same glamour path and had the same overflow and background
// defects as the note viewer (#40).
func TestIssueDetailKeepsFrame(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(prev)

	d := &issueDetailPane{project: "group/repo", issue: &gitlab.Issue{IID: 7, Title: "Probe", Description: layoutProbeNote()}}
	for _, w := range []int{40, 100} {
		d.rendered = ""
		rows := strings.Split(d.render(w, 30), "\n")
		if len(rows) != 30 {
			t.Errorf("w=%d: %d rows, want 30", w, len(rows))
		}
		for i, r := range rows {
			if got := xansi.StringWidth(r); got != w {
				t.Errorf("w=%d row %d: width %d, want %d", w, i, got, w)
				break
			}
			if c := defaultBgCells(r); c > 0 {
				t.Errorf("w=%d row %d: %d cells on the terminal background", w, i, c)
				break
			}
		}
	}
}
