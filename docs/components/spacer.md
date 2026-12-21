# `separator.New`

Adds flexible empty space, typically between items in a `row.New`.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Opt.Weight` | `float64` | Row share. Zero keeps the default share of `1`. |
| `Opt.Fixed` | `bool` | Opt out of row sharing. |
| `Opt.Desc` | `string` | Tooltip description. |
| `Opt.Fill` | `bool` | Grow into spare height in a column. |
| `Opt.Disabled` | `bool` | Starts with input turned off. |
| `Opt.Hidden` | `bool` | Starts hidden. |

## Examples

### Flexible spacer

Push the trailing label to the end of the row.

::: example spacer
:::

### Weighted spacing

Give the spacer a larger share of the row.

::: example spacer alternate
:::
