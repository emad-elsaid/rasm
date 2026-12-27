# `column.Column`

Stack children vertically with `Column` for theme defaults.

To [initialize a column literal](/guide/plugins#initialize-widget-literals), call `Init()`.
Use `Spacing: 0` for the theme gap or `Spacing: flex.NoGap` for no gap.
If you embed the column in another widget, call `Column.InitFor` with the outer widget.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `[]rasm.Widget` | Children in display order. |
| `Items` | `[]flex.Item` | Layout rules in child order. |
| `Align` | `bool` | Joins children into one aligned block. |
| `Spacing` | `int` | Gap in pixels. Zero uses the default gap. Use `flex.NoGap` for no gap. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### Default vertical stack

Two labels use the column's default spacing.

::: example column
:::

### Custom spacing and padding

The configured column uses a larger pixel gap and inset.

::: example column alternate
:::
