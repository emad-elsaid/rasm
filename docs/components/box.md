# `box.Box`

Creates a column with the theme box background.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `[]rasm.Widget` | Children in display order. |
| `Items` | `[]flex.Item` | Layout rules in child order. |
| `Align` | `bool` | Joins children into one aligned block. |
| `Spacing` | `int` | Gap in pixels. Zero uses the default gap. Use `flex.NoGap` for no gap. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### Default themed box

The box groups two labels on the theme background.

::: example box
:::

### Inset box with larger gap

The padding and spacing make the grouping more pronounced.

::: example box alternate
:::
