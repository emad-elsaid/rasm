# `grid.New`

Arrange children in equal-width columns. `Grid` defaults to two
columns. `grid.New` accepts explicit grid and stack options.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `grid.New` | `grid.Opt, ...rasm.Widget` | Configurable grid. |
| `grid.Opt.Columns` | `*int` | Column count. Use `nil` for two columns. |
| `grid.Opt.Opt` | `Opt` | Shared component and motion options. |
| `grid.Opt.Align` | `bool` | Joins children into one aligned block. |
| `grid.Opt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme default. |
| `grid.Opt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default two-column grid

Four labels flow through the default grid.

::: example grid
:::

### Three-column grid

An explicit column count changes the flow visibly.

::: example grid alternate
:::
