# `grid.New`

Arrange children in equal-width columns. `Grid` defaults to two
columns. `grid.New` accepts explicit grid and stack options.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `grid.New` | `grid.Opt, ...rasm.Widget` | Configurable grid. |
| `grid.Opt.Columns` | `*int` | Column count. Use `nil` for two columns. |
| `grid.Opt.StackOpt` | `StackOpt` | Shared sizing and stack layout options. |
| `StackOpt.Opt` | `Opt` | Shared component and motion options. |
| `StackOpt.Align` | `bool` | Joins children into one aligned block. |
| `StackOpt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme default. |
| `StackOpt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default two-column grid

Four labels flow through the default grid.

::: example grid
:::

### Three-column grid

An explicit column count changes the flow visibly.

::: example grid alternate
:::
