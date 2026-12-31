# <picture><source media="(prefers-color-scheme: dark)" srcset="_docs/mark-dark.svg"><source media="(prefers-color-scheme: light)" srcset="_docs/mark-light.svg"><img alt="" src="_docs/mark-light.svg" height="26"></picture> diff

[![Go Reference](https://pkg.go.dev/badge/github.com/andreyvit/diff.svg)](https://pkg.go.dev/github.com/andreyvit/diff)
[![CI](https://github.com/andreyvit/diff/actions/workflows/go.yml/badge.svg?branch=master)](https://github.com/andreyvit/diff/actions/workflows/go.yml)

Show string differences in Go tests.

```go
if e, a := expected, actual; e != a {
    t.Errorf("unexpected result:\n%s", diff.LineDiff(e, a))
}
```

Output of `diff.LineDiff("one\ntwo\nthree", "one\n2\nthree")`:

```diff
 one
-two
+2
 three
```

`-` marks expected lines, `+` marks actual lines, and a leading space marks unchanged lines.

- For long texts, `diff.LineDiffHunks(e, a, 3)` shows changes with three lines of context.
- For short strings, `diff.CharacterDiff(e, a)` shows an inline diff using `(++added++)` and `(~~deleted~~)`.
- To see CRLF, trailing spaces, or a missing final newline, call `diff.LineDiff(diff.QuoteLines(e), diff.QuoteLines(a))`.
- To ignore indentation and trailing spaces, apply `diff.TrimLinesInString` to both inputs before comparing and diffing. `diff.NormalizeLineWhitespace` also collapses whitespace within lines, including inside quoted strings. Both remove outer blank lines and keep blank lines in the middle.

Requires Go 1.21+.

```sh
go get github.com/andreyvit/diff@latest
```

[API reference and examples on pkg.go.dev](https://pkg.go.dev/github.com/andreyvit/diff) · [MIT License](LICENSE)
