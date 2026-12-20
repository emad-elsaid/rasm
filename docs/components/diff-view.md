# Diff View

`diffview.New(patch, opt)` displays a unified patch. Click a hunk header to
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
