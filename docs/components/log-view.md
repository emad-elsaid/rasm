# Log view

`logview.LogView` displays log records with terminal escape sequences for
text color and bold formatting. The view follows new output until the user scrolls away.

## Filter a build log

Type `pass` to show only the two passing test records. Clear the search
field to restore the full build log.

::: example log-view
:::

`Filter` sets the initial case-insensitive filter. `SetFilter("")` shows all
records again. `Len()` counts matching records and `Line(i)` reads a matching
line. `Clear()` removes the records.

```go
log := rasm.Init(&logview.LogView{Rows: 8})
log.Append("started", "\x1b[1;31mERROR\x1b[0m: missing file")
log.SetFilter("error")
```

Call `Append` on the UI goroutine with complete records. Both `\n` and `\r\n`
split records. A final newline terminates the last record. Each line starts
with the theme color. Escape sequences support bold, 16 foreground colors,
and resets. The viewer doesn't emulate a terminal.

The filter matches substrings in plain text. Scrolling up pauses tail following.
To resume, scroll or resize the view to reach the bottom, or set a filter.
`Clear` keeps the filter. History grows until you clear it.
