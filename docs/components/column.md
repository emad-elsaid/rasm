# kit.NewColumn

Stacks children vertically. `Column` uses theme defaults; `NewColumnWith`
accepts `StackOpts`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `NewColumn(children...)` | `...kit.Widget` | Column with default options. |
| `NewColumnWith` | `StackOpts, ...kit.Widget` | Column with options. |
| `StackOpts.Opts` | `Opts` | Shared component and motion options. |
| `StackOpts.Align` | `bool` | Joins children into one aligned block. |
| `StackOpts.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
| `StackOpts.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default vertical stack

Two labels use the column's default spacing.

::: example column
:::

### Custom spacing and padding

The configured column uses a larger pixel gap and inset.

::: example column alternate
:::
