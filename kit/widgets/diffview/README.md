# Diff view

```go
view := diffview.New("@@ -1 +1 @@\n-old\n+new\n", diffview.Opt{Rows: 8})
view.SetMode(diffview.SideBySide)
view.SetCollapsed(0, true)
```

Supply unified patch text with `@@ ` headers. `Unified` is the default.
`SideBySide` pairs consecutive deletions and additions in order and repeats
context on both sides. Missing-newline markers stay on the side of the preceding
line. Long lines are clipped to their column. Wheel scrolling
moves both columns together.

Click a heading to fold it. `HunkCount` and `Hunk(i)` expose the original
heading and current fold state by zero-based index. Switching modes preserves
folds; `SetPatch` opens all hunks and returns to the top. Use `diff ` file
separators for multiple files. The viewer does not generate or apply patches.
