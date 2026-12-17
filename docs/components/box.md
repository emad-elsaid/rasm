# kit.NewBox

Creates a column with the theme box background.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `NewBox(children...)` | `...kit.Widget` | Creates a box with default options. |
| `NewBoxWith(opts, children...)` | `StackOpts, ...kit.Widget` | Box with options. |
| `StackOpts.Opts` | `Opts` | Shared component and motion options. |
| `StackOpts.Align` | `bool` | Joins children into one aligned block. |
| `StackOpts.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
| `StackOpts.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default themed box

The box groups two labels on the theme background.

::: example box
:::

### Inset box with larger gap

The padding and spacing make the grouping more pronounced.

::: example box alternate
:::
