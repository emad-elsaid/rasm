# kit.NewGrid

Flows children through equal-width columns. `Grid` defaults to two
columns; `NewGridWith` accepts explicit grid and stack options.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `NewGrid(children...)` | `...kit.Widget` | Grid with two columns by default. |
| `NewGridWith` | `GridOpts, ...kit.Widget` | Configurable grid. |
| `GridOpts.Columns` | `*int` | Column count; nil defaults to two. |
| `GridOpts.StackOpts` | `StackOpts` | Shared sizing and stack layout options. |
| `StackOpts.Opts` | `Opts` | Shared component and motion options. |
| `StackOpts.Align` | `bool` | Joins children into one aligned block. |
| `StackOpts.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
| `StackOpts.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default two-column grid

Four labels flow through the default grid.

::: example grid
:::

### Three-column grid

An explicit column count changes the flow visibly.

::: example grid alternate
:::
