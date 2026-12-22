# Rich text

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

`Richtext` is a read-only, selectable widget. Concatenate runs without implicit
spaces. Use `\n` for a hard break and `\n\n` for a blank line.

```go
doc := richtext.New([]richtext.Run{
    {Text: "Setup\n", Bold: true, Scale: 1.5},
    {Text: "Run "},
    {Text: "go build", Code: true},
    {Text: " or read the "},
    {Text: "guide", Italic: true, Link: "/guide"},
}, richtext.Opt{OnLink: openGuide})
```

`OnLink` receives the target only for a click within the same run. The app
decides what to open. `SetRuns` copies the input and resets the selection.
`HeightForWidth(rd, pixels)` measures wrapped content before placement.

Drag in either direction or Shift-click to extend from the original anchor.
Use Ctrl+A to select all and Ctrl+C to copy plain text. Escape and focus loss
clear selection and cancel pending links. Hiding or disabling a selected block
clears the selection across blocks. Adjacent visible, enabled `Richtext` siblings form one
selection in child order. `SelectedText()` inserts a newline between blocks
and preserves explicit breaks, omitting visual wraps. Other widgets separate
selection groups.

Wrapping preserves spaces and tabs, then uses UTF-8 cursor steps for oversized words.
Tabs display as four spaces and copy as a single tab.
Text flows from left to right. Code uses the system monospace family when available.
