// Package diff provides quick and easy string diffing functions based on
// github.com/sergi/go-diff, mainly for diffing strings in tests.
//
// Line prefixes (' ', '-', '+') and CharacterDiff markers ((++...++) and
// (~~...~~)) are stable. Which lines or characters are marked as changed
// may vary between releases and, on large inputs, between runs due to
// go-diff's timeout.
package diff
