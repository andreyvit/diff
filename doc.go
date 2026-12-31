// Package diff provides quick and easy string diffing functions based on
// github.com/sergi/go-diff, mainly for diffing strings in tests.
//
// Use [LineDiff] or [LineDiffAsLines] for full line-by-line diffs,
// [LineDiffHunks] to show only changes with nearby context on long inputs,
// and [CharacterDiff] for short inline diffs. Before comparing and diffing,
// use [QuoteLines] to expose invisible whitespace or line-ending differences,
// or use [TrimLinesInString] or [NormalizeLineWhitespace] to trim lines or
// collapse whitespace runs.
//
// All functions are stateless and safe for concurrent use.
//
// Line prefixes (' ', '-', '+') and [CharacterDiff] markers ((++...++) and
// (~~...~~)) are stable. Which lines or characters are marked as changed may
// vary between releases and, on large inputs, between runs due to go-diff's
// timeout.
package diff
