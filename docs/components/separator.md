# `separator.Separator`

Adds vertical separation, optionally drawing a horizontal line.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Line` | `bool` | Draw a line when true. |
| `Factor` | `float64` | Size in units. Zero selects 0.5. Use `separator.NoSpace` for a single pixel. |

## Examples

### Line separator

Separate two sections with a visible rule.

::: example separator
:::

### Larger gap

Increase the separation size without drawing a line.

::: example separator alternate
:::
