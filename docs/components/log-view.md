# Log view

`logview.New(opt)` displays log records with terminal escape sequences for
text color and bold formatting. The view follows new output until the user scrolls away.

## Filter a build log

Type `pass` to show only the two passing test records. Clear the search
field to restore the full build log.

::: example log-view
:::

`Filter` sets the initial case-insensitive filter. `SetFilter("")` shows all
records again. `Len()` counts matching records and `Line(i)` reads a matching
line. `Clear()` removes the records.
