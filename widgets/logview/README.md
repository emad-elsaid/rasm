# Log view

```go
log := logview.New(logview.Opt{Rows: 8})
log.Append("started", "\x1b[1;31mERROR\x1b[0m: missing file")
log.SetFilter("error")
```

Call `Append` on the UI goroutine with complete records. LF and CRLF split
records; one final newline terminates the last record. Each line starts with
the theme color. ANSI SGR supports bold, 16 foreground colors and resets.
This is a line viewer, without cursor movement or terminal emulation.

`Len` and `Line(i)` refer to case-insensitive substring matches in plain
text. An empty filter restores all lines. Scrolling up pauses tail following;
reaching the bottom by scrolling or resizing, or setting a filter, resumes it. `Clear` releases
the stored lines and keeps the filter. History grows until cleared.
