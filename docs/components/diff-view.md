# Diff view

`diffview.DiffView` displays a unified patch. Click a hunk header to
collapse or expand its lines.

## Example

::: example diff-view
:::

## Options and methods

`Mode` defaults to `diffview.Unified`, which stacks deletions and additions.
`diffview.SideBySide` pairs them in adjacent columns. `Rows` defaults to ten.

Use `SetMode` to switch layouts and `SetPatch` to replace the patch.
`HunkCount()` and `Hunk(index)` expose the parsed changes. To collapse
the first hunk programmatically, call `view.SetCollapsed(0, true)`.

```go
view := rasm.Init(&diffview.DiffView{
    Patch: "@@ -1 +1 @@\n-old\n+new\n", Rows: 8,
})
view.SetMode(diffview.SideBySide)
view.SetCollapsed(0, true)
```

Supply unified patch text with `@@ ` headers.
`SideBySide` pairs consecutive deletions and additions in order and repeats
context on both sides. Missing-newline markers stay on the side of the preceding
line. Each column clips long lines. Wheel scrolling
moves both columns together.

`Hunk(i)` returns the original heading and current fold state by zero-based
index. Switching modes preserves folds. `SetPatch` opens all hunks and returns
to the top. Use `diff ` file separators for multiple files. The viewer doesn't
generate or apply patches.
