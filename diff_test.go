package diff

import (
	"strconv"
	"strings"
	"testing"
)

func Test_canUseLineMode(t *testing.T) {
	s := strings.Repeat("\n", 556_029) + "x"
	if !canUseLineMode(s, s) || canUseLineMode(s, s+"\ny") {
		t.Fatal("incorrect line-mode cutoff")
	}
}

func Test_CharacterDiff_NoChanges(t *testing.T) {
	actual := CharacterDiff("abc", "abc")
	expected := "abc"
	if actual != expected {
		t.Errorf("Got %#v instead of %#v", actual, expected)
	}
}

func Test_CharacterDiff_SomeChanges(t *testing.T) {
	actual := CharacterDiff("abc", "abdef")
	expected := "ab(~~c~~)(++def++)"
	if actual != expected {
		t.Errorf("Got %#v instead of expected %#v", actual, expected)
	}
}

func Test_CharacterDiff_TooManyLinesForLineMode(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large line-mode regression test in short mode")
	}
	var buf strings.Builder
	for i := 0; i < 1_120_000; i++ {
		buf.WriteString(strconv.FormatInt(int64(i), 36))
		buf.WriteByte('\n')
	}
	a := buf.String()
	b := "!" + strings.Repeat("?", 100) + "!"
	if actual, expected := CharacterDiff(a, b), "(~~"+a+"~~)(++"+b+"++)"; actual != expected {
		t.Errorf("Got %.200q instead of expected %.200q", actual, expected)
	}
}

func Test_LineDiff_NoChanges(t *testing.T) {
	o(t, "abc", "abc", " abc")
}

func Test_LineDiff_EverythingChanged(t *testing.T) {
	o(t, "abc", "def", "-abc\n+def")
}

func Test_LineDiff_AddedLine(t *testing.T) {
	o(t, "abc\nxyz", "abc\ndef\nxyz", " abc\n+def\n xyz")
}

func Test_LineDiff_AddedMultipleLines(t *testing.T) {
	o(t, "abc\nxyz", "abc\ndef\nghi\njkl\nxyz", " abc\n+def\n+ghi\n+jkl\n xyz")
}

func Test_LineDiff_DeletedLine(t *testing.T) {
	o(t, "abc\ndef\nxyz", "abc\nxyz", " abc\n-def\n xyz")
}

func Test_LineDiff_DeletedMultipleLines(t *testing.T) {
	o(t, "abc\ndef\nghi\njkl\nxyz", "abc\nxyz", " abc\n-def\n-ghi\n-jkl\n xyz")
}

func Test_LineDiff_ReplacedLine(t *testing.T) {
	o(t, "abc\ndef\nxyz", "abc\nghi\nxyz", " abc\n-def\n+ghi\n xyz")
}

func Test_LineDiff_ReplacedMultipleLines(t *testing.T) {
	o(t, "abc\ndef\nghi\nxyz", "abc\njkl\nnop\nxyz", " abc\n-def\n-ghi\n+jkl\n+nop\n xyz")
}

func Test_LineDiff_ReplacedPartOfLine(t *testing.T) {
	o(t, "abc\ndef\nxyz", "abc\ndxf\nxyz", " abc\n-def\n+dxf\n xyz")
}

func Test_LineDiff_ReplacedPartsOfMultipleConsecutiveLines(t *testing.T) {
	o(t, "abc\ndef\nghi\njkl\nxyz", "abc\ndxf\nghix\nxjkl\nxyz", " abc\n-def\n-ghi\n-jkl\n+dxf\n+ghix\n+xjkl\n xyz")
}

func Test_LineDiff_ReplacedTrailingPartOfLastLine(t *testing.T) {
	o(t, "abc\ndef\nxyz", "abc\ndef\nxyzuv", " abc\n def\n-xyz\n+xyzuv")
}

func Test_LineDiff_LongInput(t *testing.T) {
	o(t,
		"line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nline 10\nline 11\nline 12\nline 13\nline 14",
		"changed 1\nline 2\nline 3\nline 4\nline 5\nline 6\nchanged 3\nline 9\nline 10\nline 11\nline 12\nline 13\nchanged 2",
		"-line 1\n+changed 1\n line 2\n line 3\n line 4\n line 5\n line 6\n-line 7\n-line 8\n+changed 3\n line 9\n line 10\n line 11\n line 12\n line 13\n-line 14\n+changed 2")
}

func o(t *testing.T, a, b, expected string) {
	actual := LineDiff(a, b)
	if actual != expected {
		t.Logf("Actual:\n%v\n\nExpected:\n%v", actual, expected)
		t.Errorf("Got %#v instead of expected %#v", actual, expected)
	}
}
