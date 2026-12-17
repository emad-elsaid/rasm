# Histogram

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides a display-only image
histogram. Bin values are in the range 0..1.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `bins` | `[]float64` | Bin values; RGB data is interleaved red, green, blue. |
| `Channels` | `int` | `1` for luma (default) or `3` for interleaved RGB. |
| `Height` | `*float64` | Widget height; nil keeps the default of 5 units. |
| `Opt` | `kit.Opt` | Shared description, sizing, visibility, events, and motion options. |

## Examples

### A luma histogram

Display one channel of image intensity.

::: example editor-histogram
:::

### An RGB histogram

Display separate red, green, and blue distributions.

::: example editor-histogram alternate
:::
