# `row.New`

A row divides available width equally by default. Set `Items` to give
children different proportions or keep a child at its natural width.

Use [Flex](/components/flex) to wrap children onto another line.

## Row attributes

| Attribute | Type | Description |
|---|---|---|
| `row.New` | `row.Opt, ...rasm.Widget` | Row with options. |
| `row.Opt.Opt` | `Opt` | Shared component and motion options. |
| `row.Opt.Items` | `[]flex.Item` | Layout rules in child order. |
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
