# Code view

`codeview.Codeview` displays read-only source. For editable text,
use [Code Editor](/components/code-editor).

## Example

::: example code-view
:::

`Language` accepts a Chroma lexer name or alias. Unknown names display plain
text. `MaxLines` limits the preferred height, defaulting to twelve lines.
`SetSource` replaces the snippet and `Copy()` copies the source.

```go
listing := rasm.Init(&codeview.Codeview{
    Source: source, Language: "go", LineNumbers: true, MaxLines: 8,
})
listing.SetSource(updatedSource)
```

The natural height includes a toolbar and up to `MaxLines` rows.
Scroll vertically with the wheel and horizontally with Shift-wheel
or a horizontal trackpad gesture. At the edge, scrolling passes to the parent.

The Copy button and `listing.Copy()` write the original source to the context
clipboard. Tabs display as four spaces. Replacing the source resets both offsets.
