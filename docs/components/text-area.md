# Text area {#textarea}

Use `textarea.Textarea` to edit multiple lines of text.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Text` | `string` | Initial text. |
| `Rows` | `int` | Natural height in lines. Zero keeps the toolkit default of 8. |
| `OnChange` | `func(string)` | Called when the text changes. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

Use `textarea.SetSpans` to style byte ranges. On each `textarea.TextSpan`,
set `HasColor` to apply `Color` to the text and `HasBackgroundColor` to apply
`BackgroundColor` behind it.

## Examples

### Three-row text area

Edit the two lines of delivery instructions. Press Enter to add another line.

::: example text-area
:::

### Eight-row text area

The default height is eight rows, leaving room to extend this shot list.

::: example text-area alternate
:::
