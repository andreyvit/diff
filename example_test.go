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
