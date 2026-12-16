# ui.Row

Places children horizontally. Children share available width by weight
unless `Fixed` is set.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Row(children...)` | `...*kit.Node` | Creates a row with default options. |
| `RowWith(opts, children...)` | `StackOpts, ...*kit.Node` | Row with options. |
| `StackOpts.Opts` | `Opts` | Shared component and motion options. |
| `StackOpts.Align` | `bool` | Joins children into one aligned block. |
| `StackOpts.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
| `StackOpts.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default horizontal row

Two labels occupy adjacent row positions.

::: example row
:::

### Fixed label and custom gap

The label keeps natural width and the row adds a visible gap.

::: example row alternate
:::
