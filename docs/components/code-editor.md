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
