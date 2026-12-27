# Code editor

`codeeditor.New(source, opt)` edits multiline source with Go highlighting by
default. For read-only snippets, use [Code View](/components/code-view).

## Example

::: example code-editor
:::

## Language callbacks

| Option | Result |
| --- | --- |
| `Highlight(source)` | `[]textarea.TextSpan` to style the source. |
| `Diagnose(source)` | `[]codeeditor.Diagnostic` with a message and byte range `[Start, End)`. |
| `Complete(source, caret)` | `[]string` of completion candidates. |

These callbacks run synchronously. `Diagnostics()` returns the current
diagnostics. `Fold(first, last)` uses zero-based line indices. `Unfold()`
restores the hidden lines. `TextValue()` returns the full source.

`IndexAt(x, y)` maps window coordinates to a byte offset in the full source without opening the fold.
The embedded text area's caret and selection helpers use offsets in the displayed text.
Call `editor.Unfold()` before passing a source offset to `textarea.SetCaret` or `textarea.SetSelection`.

```go
editor := codeeditor.New("package main\n", codeeditor.Opt{
    Rows: 16,
    Complete: func(source string, caret int) []string {
        return []string{"print", "println"}
    },
    Diagnose: func(source string) []codeeditor.Diagnostic {
        if i := strings.Index(source, "TODO"); i >= 0 {
            return []codeeditor.Diagnostic{{
                Start: i, End: i + 4, Message: "Unfinished",
            }}
        }
        return nil
    },
})
```

`CodeEditor` embeds `textarea.Textarea` for editing, scrolling, selection,
text composition, and undo grouping. `SetTextValue` replaces text silently.
`SetValueString` notifies on change. Use editor methods for document mutations.

For another language, supply `Highlight`. Diagnostics tint ranges and show
the message at the caret. Callbacks use UTF-8 byte offsets and run on the UI
goroutine over the full source without a language server.

Ctrl+Space requests choices. Up/Down cycles the displayed candidate, Escape
cancels, and Tab/Enter replaces the selection or preceding identifier prefix.
Ctrl+Shift+F folds selected lines or expands the current fold. `Fold(first, last)`
keeps the first line and hides through the last, inclusive. You can collapse
one range at a time. `Unfold()` or the next key restores the source before
editing. Folding alone emits no document change.
