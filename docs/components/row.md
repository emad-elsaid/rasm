# `row.New`

Places children horizontally. Children share available width by weight
unless you set `Fixed`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `row.New` | `row.Opt, ...rasm.Widget` | Row with options. |
| `row.Opt.Opt` | `Opt` | Shared component and motion options. |
| `row.Opt.Align` | `bool` | Joins children into one aligned block. |
| `row.Opt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme gap. |
| `row.Opt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default horizontal row

Two labels occupy adjacent row positions.

::: example row
:::

### Fixed label and custom gap

The label keeps natural width and the row adds a visible gap.

::: example row alternate
:::
