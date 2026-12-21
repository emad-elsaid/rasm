# Histogram

`github.com/emad-elsaid/rasm/widgets/histogram` provides a display-only image
histogram. Bin values are in the range 0..1.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `bins` | `[]float64` | Bin values. For three channels, interleave red, green, and blue values in that order for each bin. |
| `Channels` | `int` | Use `1` for luma or `3` for interleaved color channels. The default is `1`. |
| `Height` | `*float64` | Widget height. Use `nil` for the default of 5 units. |
| `Opt` | `rasm.Opt` | Shared description, sizing, visibility, events, and motion options. |

## Examples

### A luma histogram

Display one channel of image intensity.

::: example editor-histogram
:::

### A three-channel histogram {#an-rgb-histogram}

Display separate red, green, and blue distributions.

::: example editor-histogram alternate
:::
