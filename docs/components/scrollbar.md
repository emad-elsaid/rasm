# Scrollbar

A stand-alone Tk-style scrollbar. `First` and `Last` describe the visible
interval as fractions of the content.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Horizontal` | `bool` | Use horizontal instead of vertical orientation. |
| `Value` | `float64` | Start fraction of the visible interval. |
| `Factor` | `float64` | End fraction of the visible interval. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | start with input turned off. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

## Examples

### Vertical scrollbar

Drag the thumb, click the track, or scroll over the bar to move through
20 items. Five are visible at once, so the thumb spans a quarter of the track.

::: example scrollbar
:::

### Horizontal scrollbar

Drag the thumb to move a fixed 45% interval along the horizontal track.

::: example scrollbar alternate
:::
