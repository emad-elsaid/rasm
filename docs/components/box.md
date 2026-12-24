# `box.New`

Creates a column with the theme box background.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `box.New` | `box.Opt, ...rasm.Widget` | Box with options. |
| `box.Opt.Opt` | `Opt` | Shared component and motion options. |
| `box.Opt.Items` | `[]flex.Item` | Layout rules in child order. |
| `box.Opt.Align` | `bool` | Joins children into one aligned block. |
| `box.Opt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme default. |
| `box.Opt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default themed box

The box groups two labels on the theme background.

::: example box
:::

### Inset box with larger gap

The padding and spacing make the grouping more pronounced.

::: example box alternate
:::
