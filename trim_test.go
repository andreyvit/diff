package diff

import (
	"testing"
)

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
