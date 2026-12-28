package diff

import (
	"slices"
	"testing"
)

func TestTrimLines(t *testing.T) {
	for _, tt := range []struct {
		input, want []string
	}{
		{[]string{}, []string{}},
		{[]string{"  a\t ", "\tb  "}, []string{"a", "b"}},
		{[]string{" ", "a   b", "\t", "a\tb", ""}, []string{"", "a   b", "", "a\tb", ""}},
	} {
		if got := TrimLines(tt.input); !slices.Equal(got, tt.want) {
			t.Errorf("TrimLines(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestLineWhitespace(t *testing.T) {
	for _, tt := range []struct {
		input, trimmed, normalized string
	}{
		{"  a\t ", "a", "a"},
		{"  a\t \n\t b  ", "a\nb", "a\nb"},
		{"\n\na\n\n", "a", "a"},
		{"a   b", "a   b", "a b"},
		{"a\tb", "a\tb", "a b"},
		{"a b", "a b", "a b"},
		{"ab", "ab", "ab"},
		{"a\n\nb", "a\n\nb", "a\n\nb"},
		{"a\n   \nb", "a\n\nb", "a\n\nb"},
		{"a\nb", "a\nb", "a\nb"},
		{"a\r\nb", "a\nb", "a\nb"},
		{"a\rb", "a\rb", "a b"},
		{"a\u00a0b", "a\u00a0b", "a b"},
		{"a\vb", "a\vb", "a b"},
		{"a\fb", "a\fb", "a b"},
		{"a\u200bb", "a\u200bb", "a\u200bb"},
		{"", "", ""},
		{"   \n\t ", "", ""},
	} {
		if got := TrimLinesInString(tt.input); got != tt.trimmed {
			t.Errorf("TrimLinesInString(%q) = %q, want %q", tt.input, got, tt.trimmed)
		}
		if got := NormalizeLineWhitespace(tt.input); got != tt.normalized {
			t.Errorf("NormalizeLineWhitespace(%q) = %q, want %q", tt.input, got, tt.normalized)
		}
	}
}

func TestNormalizeLineWhitespaceWithLineDiff(t *testing.T) {
	expected := NormalizeLineWhitespace("  first   line\n  old\tvalue\n")
	actual := NormalizeLineWhitespace("first line\r\nold value")
	if actual != expected {
		t.Errorf("Whitespace changed the result:\n%s", LineDiff(expected, actual))
	}

	actual = NormalizeLineWhitespace("first line\n new   value ")
	if got, want := LineDiff(expected, actual), " first line\n-old value\n+new value"; got != want {
		t.Errorf("LineDiff = %q, want %q", got, want)
	}
}

func TestQuoteLines(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"", ""},
		{"\n", "\"\\n\"\n"},
		{"a", "\"a\""},
		{"a\n", "\"a\\n\"\n"},
		{"a\n\n", "\"a\\n\"\n\"\\n\"\n"},
		{"a\r\n", "\"a\\r\\n\"\n"},
		{"a  \n", "\"a  \\n\"\n"},
		{"a\tb", "\"a\\tb\""},
		{"a\\tb", "\"a\\\\tb\""},
		{"\u00a0", "\"\\u00a0\""},
		{"\u200b", "\"\\u200b\""},
		{"\ufeff", "\"\\ufeff\""},
		{"\xff", "\"\\xff\""},
	} {
		if got := QuoteLines(tt.input); got != tt.want {
			t.Errorf("QuoteLines(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
	e, a := "a\nb\nc\n", "a\r\nb \nc"
	want := "-\"a\\n\"\n-\"b\\n\"\n-\"c\\n\"\n+\"a\\r\\n\"\n+\"b \\n\"\n+\"c\""
	if got := LineDiff(QuoteLines(e), QuoteLines(a)); got != want {
		t.Errorf("quoted diff = %q, want %q", got, want)
	}
}
