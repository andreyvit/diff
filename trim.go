package diff

import (
	"strconv"
	"strings"
)

// TrimLines returns a new slice with [strings.TrimSpace] applied to each
// element without modifying input. It keeps blank elements, including those
// at either end. For a single multi-line string, see [TrimLinesInString].
func TrimLines(input []string) []string {
	result := make([]string, 0, len(input))
	for _, el := range input {
		result = append(result, strings.TrimSpace(el))
	}
	return result
}

// TrimLinesInString removes leading and trailing blank lines, applies
// [strings.TrimSpace] to each remaining line, and joins them with '\n'.
// Blank lines in the middle and whitespace within lines are kept.
//
// Apply TrimLinesInString to both inputs before comparing and diffing.
// To also collapse whitespace runs within lines, see [NormalizeLineWhitespace].
func TrimLinesInString(input string) string {
	return strings.Join(TrimLines(strings.Split(strings.TrimSpace(input), "\n")), "\n")
}

// NormalizeLineWhitespace removes leading and trailing blank lines via
// [strings.TrimSpace], trims each line, and collapses each run of Unicode
// whitespace within a line to a single space via [strings.Fields]. Lines
// are joined with '\n', and internal blank lines are kept.
//
// Apply NormalizeLineWhitespace to both strings before comparing and diffing
// them. Avoid it when indentation matters, as in Python or YAML; it also
// collapses whitespace inside quoted strings, including JSON string values.
// To preserve whitespace within lines, see [TrimLinesInString].
func NormalizeLineWhitespace(input string) string {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n")
}

// QuoteLines quotes each line, including its trailing '\n' if present, as a Go
// string literal using [strconv.Quote]. This makes trailing spaces, tabs,
// carriage returns, missing final newlines, non-printable Unicode, and invalid
// UTF-8 visible. Printable lookalikes and different Unicode normalization forms
// may still look alike.
//
// Apply QuoteLines to both inputs before calling [LineDiff] or [LineDiffHunks].
// Quoting the finished diff loses information about the original line endings.
func QuoteLines(input string) string {
	lines := strings.SplitAfter(input, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = strconv.Quote(line)
		}
	}
	return strings.Join(lines, "\n")
}
