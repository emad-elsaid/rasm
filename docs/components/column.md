# `column.New`

Stack children vertically with `Column` for theme defaults. `column.New`
accepts `column.Opt`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Tooltip` | `string` | Text to show on hover. |
| `column.New` | `column.Opt, ...rasm.Widget` | Column with options. |
| `column.Opt.Opt` | `Opt` | Shared component options. |
| `column.Opt.Items` | `[]flex.Item` | Layout rules in child order. |
| `column.Opt.Align` | `bool` | Joins children into one aligned block. |
| `column.Opt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme default. |
| `column.Opt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default vertical stack

Two labels use the column's default spacing.

::: example column
:::

### Custom spacing and padding

The configured column uses a larger pixel gap and inset.

::: example column alternate
:::
