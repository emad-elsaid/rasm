# column.New

Stacks children vertically. `Column` uses theme defaults; `column.New`
accepts `column.Opt`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `column.New` | `column.Opt, ...rasm.Widget` | Column with options. |
| `column.Opt.Opt` | `Opt` | Shared component and motion options. |
| `column.Opt.Align` | `bool` | Joins children into one aligned block. |
| `column.Opt.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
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
