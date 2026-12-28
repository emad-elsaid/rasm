# Histogram

`github.com/emad-elsaid/rasm/widgets/histogram` provides a display-only image
histogram. Bin values are in the range 0..1.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Bins` | `[]float64` | Bin values. For three channels, interleave red, green, and blue values in that order for each bin. |
| `Channels` | `int` | Use `1` for luma or `3` for interleaved color channels. The default is `1`. |
| `HeightUnits` | `float32` | Widget height. Use zero for the default of 5 units. |

The plot reads `Bins` directly. You can edit the slice in place or replace it and set `Channels`.
The plot ignores incomplete bins.
Call `histogram.SetHistogramBins(plot, bins, channels)` to copy a replacement slice and request a repaint.

## Examples

### A luma histogram

Display one channel of image intensity.

::: example editor-histogram
:::

### A three-channel histogram {#an-rgb-histogram}

Display separate red, green, and blue distributions.

::: example editor-histogram alternate
:::
