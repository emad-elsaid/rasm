# Text

Use `text.Text` to display static text without padding. To add space around the text, set `Padding` on the parent [column](/components/column).
For editable text, use a [text field](/components/text-field) or [text area](/components/text-area).

To [initialize a `text.Text` literal](/guide/plugins#initialize-widget-literals) in place,
call `Init()` or let the parent initialize it.

Call `node.SetText("Ready")` to change the caption and `node.DisplayText()` to read it.
Use `SetTextAlign` and `SetColor` to update its appearance. After you change `Icon` or `Bold`, call `Redraw()` to update the layout.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `String` | `string` | Text to display. |
| `Wrap` | `bool` | Break long lines to fit the available width. |
| `Icon` | `icons.Icon` | Optional built-in icon. |
| `ImageData` | `rasm.ImageData` | Image behind standalone text. Use `node.ImageData.SetImage` to supply pixels. |
| `Align` | `int` | `rasm.AlignLeft`, `rasm.AlignCenter`, `rasm.AlignRight`, `rasm.AlignStart`, or `rasm.AlignEnd`. |
| `Color` | `*colors.Color` | Use `nil` for the theme color or `&colors.Color{}` for transparent text. |
| `Muted` | `bool` | Use the current theme's text at 75% opacity for supporting labels. An explicit `Color` takes precedence. |
| `Bold` | `bool` | Draw text in bold. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | forward input or report scroll changes. |

## Examples

### Status label

An icon and bold text make the status easy to scan.

::: example text
:::

### Wrapped instructions

By default, the widget shortens long lines with an ellipsis. Set `Wrap` to show the full paragraph across multiple lines.

::: example text alternate
:::
