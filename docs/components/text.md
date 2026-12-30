# Text

Use `text.Text` to display static text. Set `Padding` for horizontal spacing in pixels or add padding to the parent [column](/components/column).
For editable text, use a [text field](/components/text-field) or [text area](/components/text-area).

To [initialize a `text.Text` literal](/guide/plugins#initialize-widget-literals) in place,
call `Init()` or let the parent initialize it.

Call `node.SetText("Ready")` to change the caption and `node.TextValue()` to read it.
Use `SetTextAlign` and `SetColor` to update its appearance. After you change `Bold`, call `Redraw()` to update the layout.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `String` | `string` | Text to display. |
| `Wrap` | `bool` | Break long lines to fit the available width. |
| `Padding` | `int` | Space on each side of the text in pixels. |
| `Align` | `int` | `rasm.AlignLeft`, `rasm.AlignCenter`, `rasm.AlignRight`, `rasm.AlignStart`, or `rasm.AlignEnd`. |
| `Color` | `*color.NRGBA` | Use `nil` to inherit the foreground or `&color.NRGBA{}` for transparent text. |
| `Muted` | `bool` | Use the current theme's text at 75% opacity for supporting labels. An explicit `Color` takes precedence. |
| `Bold` | `bool` | Draw text in bold. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

## Examples

### Status label

`image.IconLabel` places a decorative [image](/components/image) and a bold label in a [row](/components/row).

::: example text
:::

### Wrapped instructions

By default, the widget shortens long lines with an ellipsis. Set `Wrap` to show the full paragraph across multiple lines.

::: example text alternate
:::
