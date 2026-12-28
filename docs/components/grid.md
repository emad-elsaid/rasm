# `grid.Grid`

Arrange children in equal-width columns. `Grid` defaults to two
columns.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `[]rasm.Widget` | Children in display order. |
| `Columns` | `int` | Column count. Zero selects two columns. |
| `Align` | `bool` | Joins children into one aligned block. |
| `Spacing` | `int` | Gap in pixels. Zero uses the default gap. Use `flex.NoGap` for no gap. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### Default two-column grid

Four labels flow through the default grid.

::: example grid
:::

### Three-column grid

An explicit column count changes the flow visibly.

::: example grid alternate
:::
