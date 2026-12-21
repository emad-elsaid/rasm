# Scrollbar

A stand-alone Tk-style scrollbar. `First` and `Last` describe the visible
interval as fractions of the content.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Horizontal` | `bool` | Use horizontal instead of vertical orientation. |
| `First` | `float64` | Start fraction of the visible interval. |
| `Last` | `float64` | End fraction of the visible interval. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Weight` | `float64` | Shared option: row share. Zero keeps the default. |
| `Fixed` | `bool` | Shared option: use natural row width. |
| `Fill` | `bool` | Shared option: grow into spare column height. |
| `Disabled` | `bool` | Shared option: start with input turned off. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |
| `Initial` | `map[int]any` | Shared option: initial motion values. |
| `Animate` | `map[int]any` | Shared option: target motion values. |
| `Transition` | `map[string]any` | Shared option: motion transition settings. |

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
