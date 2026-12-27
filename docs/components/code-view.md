# Code view

`codeview.Codeview` displays read-only source. For editable text,
use [Code Editor](/components/code-editor).

## Example

::: example code-view
:::

`Language` accepts a Chroma lexer name or alias. Unknown names display plain
text. Set `MaxLines` to zero for the default limit of 12 lines.

```go
listing := rasm.Init(&codeview.Codeview{
    Source: source, Language: "go", LineNumbers: true, MaxLines: 8,
})
listing.SetSource(updatedSource)
```

`listing.SetSource(updatedSource)` resets both scroll offsets when the source
changes. To keep the offsets, assign `Source` directly. You can also set
`Language`, `LineNumbers`, `MaxLines`, `Scroll`, and `ScrollX` in the same
batch. Call `listing.Redraw()` or `ctx.Redraw()` after the edits.
Layout clamps both pixel offsets to the available range.

The natural height includes a toolbar and up to `MaxLines` rows.
Scroll vertically with the wheel and horizontally with Shift-wheel
or a horizontal trackpad gesture. At the edge, scrolling passes to the parent.

The Copy button and `listing.Copy()` write the original source to the context
clipboard. Tabs display as four spaces.
