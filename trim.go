package diff

import (
	"strconv"
	"strings"
)

// TrimLines applies TrimSpace to each string in the given array.
func TrimLines(input []string) []string {
	result := make([]string, 0, len(input))
	for _, el := range input {
		result = append(result, strings.TrimSpace(el))
	}
	return result
}

// TrimLinesInString applies TrimSpace to each line in the given string, and returns the new trimmed string. Empty lines are not removed.
func TrimLinesInString(input string) string {
	return strings.Join(TrimLines(strings.Split(strings.TrimSpace(input), "\n")), "\n")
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
