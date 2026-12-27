# Text

Use `text.Text` to display static text without padding. To add space around the text, set `Padding` on the parent [column](/components/column).
For editable text, use a [text field](/components/text-field) or [text area](/components/text-area).

You can also [initialize a `text.Text` literal](/guide/plugins#initialize-widget-literals) in place.
Call `Init()` before adding its address to the tree.

Call `node.SetText("Ready")` to change the caption and `node.DisplayText()` to read it.
Use `SetIcon`, `SetTextAlign`, `SetTextColorF`, and `SetBold` to update its appearance.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Text` | `string` | Text to display. |
| `Wrap` | `bool` | Break long lines to fit the available width. |
| `Icon` | `icons.Icon` | Optional built-in icon. |
| `Align` | `int` | `rasm.AlignLeft`, `rasm.AlignCenter`, `rasm.AlignRight`, `rasm.AlignStart`, or `rasm.AlignEnd`. |
| `ColorText` | `[4]uint8` | Text color in RGBA bytes. Set `HasColorText` to use it. |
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
