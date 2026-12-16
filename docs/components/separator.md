# ui/widgets.Separator

Adds vertical separation, optionally drawing a horizontal line.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `SeparatorOpts.Line` | `bool` | Draw a line when true. |
| `SeparatorOpts.Factor` | `*float64` | Size in units; nil defaults to `0.5`. |
| `SeparatorOpts.Opts` | `ui.Opts` | Shared component and motion options. |

## Examples

### Line separator

Separate two sections with a visible rule.

::: example separator
:::

### Larger gap

Increase the separation size without drawing a line.

::: example separator alternate
:::
