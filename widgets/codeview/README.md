# Codeview

```go
listing := codeview.New(source, codeview.Opt{
    Language: "go", LineNumbers: true, MaxLines: 8,
})
listing.SetSource(updatedSource)
```

`Language` accepts a Chroma lexer name or alias. Unknown languages display
plain text. The natural height includes a toolbar and up to `MaxLines` rows
(default 12). Scroll vertically with the wheel and horizontally with Shift-wheel
or a horizontal trackpad gesture. At the edge, scrolling passes to the parent.

The Copy button and `listing.Copy()` write the original source to the context
clipboard. Tabs display as four spaces. Replacing the source resets both offsets.
