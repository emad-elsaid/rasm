# Rich Text

`richtext.New(runs, opt)` wraps styled text and lets users select across run
boundaries. Use [Markdown](/components/markdown) for markup source.

## Example

::: example rich-text
:::

Each run supports `Bold`, `Italic`, `Code`, and a font-size multiplier
`Scale`. A zero scale inherits the surrounding size. Clicking a link without
making a selection calls `OnLink` with its target.

`SetRuns` replaces the document. `DisplayText()` returns its plain text and
`SelectedText()` returns the current selection.
