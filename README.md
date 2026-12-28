# diff

Show string differences in Go tests.

```go
if e, a := expected, actual; e != a {
    t.Errorf("unexpected result:\n%s", diff.LineDiff(e, a))
}
```

`-` marks expected lines, `+` marks actual lines, and a space marks unchanged lines.

- For long texts, `diff.LineDiffHunks(e, a, 3)` shows changes with three lines of context.

```sh
go get github.com/andreyvit/diff
```

[API and examples on pkg.go.dev](https://pkg.go.dev/github.com/andreyvit/diff)
