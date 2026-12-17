# kit.NewSpacer

Adds flexible empty space, typically between items in a `kit.NewRow`.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Opts.Weight` | `float64` | Row share; zero keeps the default share of `1`. |
| `Opts.Fixed` | `bool` | Opts out of row sharing. |
| `Opts.Desc` | `string` | Tooltip description. |
| `Opts.Fill` | `bool` | Grow into spare height in a column. |
| `Opts.Disabled` | `bool` | Starts disabled. |
| `Opts.Hidden` | `bool` | Starts hidden. |

## Examples

### Flexible spacer

Push the trailing label to the end of the row.

::: example spacer
:::

### Weighted spacing

Give the spacer a larger share of the row.

::: example spacer alternate
:::
