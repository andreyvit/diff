package diff

import (
	"strconv"
	"strings"
)

// TrimLines returns a new slice with [strings.TrimSpace] applied to each
// element. It keeps blank elements, including those at either end.
func TrimLines(input []string) []string {
	result := make([]string, 0, len(input))
	for _, el := range input {
		result = append(result, strings.TrimSpace(el))
	}
	return result
}

// TrimLinesInString removes leading and trailing blank lines and trims each line.
// Blank lines in the middle are kept.
func TrimLinesInString(input string) string {
	return strings.Join(TrimLines(strings.Split(strings.TrimSpace(input), "\n")), "\n")
}

// NormalizeLineWhitespace removes leading and trailing blank lines,
// trims each line, and collapses each run of Unicode whitespace within
// a line to a single space. Lines are separated by '\n', and internal
// blank lines are kept.
//
// Use it on both strings before comparing and diffing them. Avoid it
// when indentation matters, as in Python or YAML. It also collapses
// whitespace inside quoted strings, including JSON string values.
func NormalizeLineWhitespace(input string) string {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n")
}

// QuoteLines quotes each line, including its newline if present, as a Go
// string literal. This makes trailing spaces, tabs, carriage returns, missing
// final newlines, non-printable Unicode, and invalid UTF-8 visible.
// Printable lookalikes and different Unicode normalization forms may still
// look alike.
//
// Apply QuoteLines to both inputs before diffing. Quoting the finished
// diff loses information about the original line endings.
func QuoteLines(input string) string {
	lines := strings.SplitAfter(input, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = strconv.Quote(line)
		}
	}
	return strings.Join(lines, "\n")
}
