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
