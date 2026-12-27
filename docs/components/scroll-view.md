# `scroll.Scroll`

Clips a taller child to a fixed viewport. `Rows` sets viewport height
in widget units. `Height` specifies viewport pixels.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `rasm.Widget` | The child to scroll. |
| `HeightUnits` | `float32` | Height in units. Use zero for the default of 8. |
| `Height` | `int` | Height in pixels. Positive values override `HeightUnits`. |

## Examples

### Default viewport

The default view clips a short list to its configured row height.

::: example scroll-view
:::

### Short three-row viewport

An explicit row count makes the list require scrolling.

::: example scroll-view alternate
:::
