# `separator.New`

Adds vertical separation, optionally drawing a horizontal line.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `separator.Opt.Line` | `bool` | Draw a line when true. |
| `separator.Opt.Factor` | `*float64` | Size in units. Use `nil` for the default of `0.5`. |
| `separator.Opt.Opt` | `rasm.Opt` | Shared component and motion options. |

## Examples

### Line separator

Separate two sections with a visible rule.

::: example separator
:::

### Larger gap

Increase the separation size without drawing a line.

::: example separator alternate
:::
