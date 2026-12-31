package diff_test

import (
	"fmt"

	"github.com/andreyvit/diff"
)

func ExampleLineDiff() {
	e := "one\ntwo\nthree"
	a := "one\n2\nthree"
	fmt.Println(diff.LineDiff(e, a))
	// Output:
	//  one
	// -two
	// +2
	//  three
}

func ExampleLineDiffHunks() {
	e := "one\ntwo\nthree\nfour\nfive"
	a := "one\ntwo\n3\nfour\nfive"
	fmt.Println(diff.LineDiffHunks(e, a, 1))
	// Output:
	// @@ -2,3 +2,3 @@
	//  two
	// -three
	// +3
	//  four
}

func ExampleCharacterDiff() {
	fmt.Println(diff.CharacterDiff("status: old", "status: new"))
	// Output:
	// status: (~~old~~)(++new++)
}

func ExampleQuoteLines() {
	e := "ok\ncrlf\ntrailing\neof\n"
	a := "ok\ncrlf\r\ntrailing \neof"
	fmt.Println(diff.LineDiff(diff.QuoteLines(e), diff.QuoteLines(a)))
	// Output:
	//  "ok\n"
	// -"crlf\n"
	// -"trailing\n"
	// -"eof\n"
	// +"crlf\r\n"
	// +"trailing \n"
	// +"eof"
}

func ExampleTrimLinesInString() {
	s := "\n  key:   value  \n\n  next:  1\n"
	fmt.Println(diff.TrimLinesInString(s))
	// Output:
	// key:   value
	//
	// next:  1
}

func ExampleNormalizeLineWhitespace() {
	e := diff.NormalizeLineWhitespace("  first   line\n  old\tvalue\n")
	a := diff.NormalizeLineWhitespace("first line\r\nnew   value")
	fmt.Println(diff.LineDiff(e, a))
	// Output:
	//  first line
	// -old value
	// +new value
}
