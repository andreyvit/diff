package diff

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sergi/go-diff/diffmatchpatch"
)

const maxLineModeLines = 1_112_060

func canUseLineMode(a, b string) bool {
	// go-diff's line mode encodes unique lines as Unicode scalar values
	// and panics above 1,112,060 unique lines; total lines is a cheap upper bound.
	return strings.Count(a, "\n")+strings.Count(b, "\n")+2 <= maxLineModeLines
}

func diff(a, b string) []diffmatchpatch.Diff {
	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(a, b, canUseLineMode(a, b))
	if len(diffs) > 2 {
		diffs = dmp.DiffCleanupSemantic(diffs)
		diffs = dmp.DiffCleanupEfficiency(diffs)
	}
	return diffs
}

// CharacterDiff returns an inline diff using (++added++) and (~~deleted~~).
// It leaves markers in the input unescaped. Invalid UTF-8 bytes become
// U+FFFD, so differences between invalid bytes may disappear.
func CharacterDiff(a, b string) string {
	return diffsToString(diff(a, b))
}

func diffsToString(diffs []diffmatchpatch.Diff) string {
	var buff bytes.Buffer
	for _, diff := range diffs {
		text := diff.Text
		switch diff.Type {
		case diffmatchpatch.DiffInsert:
			buff.WriteString("(++")
			buff.WriteString(text)
			buff.WriteString("++)")
		case diffmatchpatch.DiffDelete:
			buff.WriteString("(~~")
			buff.WriteString(text)
			buff.WriteString("~~)")
		case diffmatchpatch.DiffEqual:
			buff.WriteString(text)
		}
	}
	return buff.String()
}

// LineDiff shows every line of a and b, prefixed with '-' for removals,
// '+' for additions, and a space for unchanged lines. Equal non-empty
// inputs show all lines. LineDiff splits on '\n' and keeps any '\r'.
// If the shared last line differs only in its final newline, LineDiff
// shows that line as both removed and added.
func LineDiff(a, b string) string {
	return strings.Join(LineDiffAsLines(a, b), "\n")
}

// LineDiffAsLines returns the lines of [LineDiff] without their '\n'
// separators, keeping any '\r'. Each entry is non-empty and starts with
// '-' for a line removed from a, '+' for a line added in b, or a space
// for an unchanged line. Equal inputs keep all lines. A change to just
// the final newline produces a removal and an addition for the last line.
func LineDiffAsLines(a, b string) []string {
	output := []string{}
	for _, d := range lineDiffs(terminateLastLine(a), terminateLastLine(b)) {
		if d.Text == "" {
			continue
		}
		prefix := " "
		switch d.Type {
		case diffmatchpatch.DiffDelete:
			prefix = "-"
		case diffmatchpatch.DiffInsert:
			prefix = "+"
		}
		for _, line := range strings.Split(strings.TrimSuffix(d.Text, "\n"), "\n") {
			output = append(output, prefix+line)
		}
	}

	// Restore a final newline change, keeping deletions before insertions.
	last := len(output) - 1
	if last >= 0 && output[last][0] == ' ' && strings.HasSuffix(a, "\n") != strings.HasSuffix(b, "\n") {
		line := output[last][1:]
		i := last
		for i > 0 && output[i-1][0] == '+' {
			i--
		}
		output[last] = "+" + line
		output = slices.Insert(output, i, "-"+line)
	}
	return output
}

func terminateLastLine(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

// lineDiffs expects each non-empty input to end in a newline.
func lineDiffs(a, b string) []diffmatchpatch.Diff {
	p := 0
	for i := 0; i < min(len(a), len(b)) && a[i] == b[i]; i++ {
		if a[i] == '\n' {
			p = i + 1
		}
	}
	ia, ib, suf := len(a), len(b), 0
	for ia > p && ib > p && a[ia-1] == b[ib-1] {
		ia--
		ib--
		if (ia == p || a[ia-1] == '\n') && (ib == p || b[ib-1] == '\n') {
			suf = len(a) - ia
		}
	}

	var diffs []diffmatchpatch.Diff
	if p > 0 {
		diffs = append(diffs, diffmatchpatch.Diff{Type: diffmatchpatch.DiffEqual, Text: a[:p]})
	}
	if midA, midB := a[p:len(a)-suf], b[p:len(b)-suf]; midA != "" || midB != "" {
		diffs = append(diffs, middleDiffs(midA, midB)...)
	}
	if suf > 0 {
		diffs = append(diffs, diffmatchpatch.Diff{Type: diffmatchpatch.DiffEqual, Text: a[len(a)-suf:]})
	}
	return diffs
}

func middleDiffs(a, b string) []diffmatchpatch.Diff {
	replace := []diffmatchpatch.Diff{
		{Type: diffmatchpatch.DiffDelete, Text: a},
		{Type: diffmatchpatch.DiffInsert, Text: b},
	}
	if a == "" || b == "" || !canUseLineMode(a, b) {
		return replace
	}
	if strings.Count(a, "\n")+strings.Count(b, "\n") == 2 {
		return replace // DiffBisect panics on one line vs one line.
	}
	dmp := diffmatchpatch.New()
	x, y, lines := dmp.DiffLinesToChars(a, b)
	if before, after, ok := strings.Cut(y, x); ok {
		return dmp.DiffCharsToLines([]diffmatchpatch.Diff{
			{Type: diffmatchpatch.DiffInsert, Text: before},
			{Type: diffmatchpatch.DiffEqual, Text: x},
			{Type: diffmatchpatch.DiffInsert, Text: after},
		}, lines)
	}
	if before, after, ok := strings.Cut(x, y); ok {
		return dmp.DiffCharsToLines([]diffmatchpatch.Diff{
			{Type: diffmatchpatch.DiffDelete, Text: before},
			{Type: diffmatchpatch.DiffEqual, Text: y},
			{Type: diffmatchpatch.DiffDelete, Text: after},
		}, lines)
	}
	deadline := time.Now().Add(dmp.DiffTimeout)
	dmp.DiffTimeout = 0 // Disables diffHalfMatch, which ignores the deadline.
	diffs := dmp.DiffCleanupMerge(dmp.DiffBisect(x, y, deadline))
	return dmp.DiffCharsToLines(diffs, lines)
}

// LineDiffHunks returns the changed lines of [LineDiff] with up to
// contextLines unchanged lines on each side and unified @@ hunk headers.
// For contextLines <= 0, it shows only changes and headers. It returns
// an empty string if and only if a == b.
//
// The output is for human reading. It omits file headers and markers
// for missing final newlines.
func LineDiffHunks(a, b string, contextLines int) string {
	if a == b {
		return ""
	}
	lines := LineDiffAsLines(a, b)
	context := min(max(contextLines, 0), len(lines))
	type hunk struct{ start, end int }
	var hunks []hunk
	for i, line := range lines {
		if line[0] == ' ' {
			continue
		}
		start, end := max(0, i-context), min(len(lines), i+1+context)
		if n := len(hunks); n > 0 && start <= hunks[n-1].end {
			hunks[n-1].end = end
		} else {
			hunks = append(hunks, hunk{start, end})
		}
	}

	var output []string
	oldLine, newLine, pos := 1, 1, 0
	for _, h := range hunks {
		// Only unchanged lines occur between hunks.
		oldLine += h.start - pos
		newLine += h.start - pos
		oldStart, newStart := oldLine, newLine
		for _, line := range lines[h.start:h.end] {
			if line[0] != '+' {
				oldLine++
			}
			if line[0] != '-' {
				newLine++
			}
		}
		header := fmt.Sprintf("@@ -%s +%s @@", formatHunkRange(oldStart, oldLine-oldStart), formatHunkRange(newStart, newLine-newStart))
		output = append(output, header)
		output = append(output, lines[h.start:h.end]...)
		pos = h.end
	}
	return strings.Join(output, "\n")
}

func formatHunkRange(start, count int) string {
	switch count {
	case 0:
		return fmt.Sprintf("%d,0", start-1)
	case 1:
		return strconv.Itoa(start)
	default:
		return fmt.Sprintf("%d,%d", start, count)
	}
}
