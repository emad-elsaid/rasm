# Code editor

```go
editor := codeeditor.New("package main\n", codeeditor.Opt{
    Rows: 16,
    Complete: func(source string, caret int) []string {
        return []string{"print", "println"}
    },
    Diagnose: func(source string) []codeeditor.Diagnostic {
        if i := strings.Index(source, "TODO"); i >= 0 {
            return []codeeditor.Diagnostic{{Start: i, End: i+4, Message: "Unfinished"}}
        }
        return nil
    },
})
```

`CodeEditor` embeds `textarea.Textarea` for editing, scrolling, selection, IME and
undo grouping. `TextValue()` reads full source. `SetTextValue` replaces silently;
`SetValueString` notifies on change. Use editor methods for document mutations.

Go token highlighting is built in. Supply `Highlight` returning `[]textarea.TextSpan`
for another language. Diagnostics tint ranges and show the message at the caret.
Offsets are UTF-8 bytes, ends exclusive. Services run synchronously on the UI
goroutine over the full source; no language server is required or started.

Ctrl+Space requests choices. Up/Down cycles the displayed candidate, Escape
cancels, and Tab/Enter replaces the selection or preceding identifier prefix.
Ctrl+Shift+F folds selected lines or expands the current fold. `Fold(first, last)`
keeps the first line and hides through the last, zero-based inclusive. One range
can be collapsed at a time; `Unfold()` or the next key restores the source before
editing. Folding alone emits no document change.
