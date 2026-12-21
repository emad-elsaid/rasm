# Code view

`codeview.New(source, opt)` displays read-only source. For editable text,
use [Code Editor](/components/code-editor).

## Example

::: example code-view
:::

`Language` accepts a Chroma lexer name or alias. Unknown names display plain
text. `MaxLines` limits the preferred height, defaulting to twelve lines.
`SetSource` replaces the snippet and `Copy()` copies the source.
