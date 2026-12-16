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
| `Weight` | `float64` | Shared option: row share; zero keeps default. |
| `Fixed` | `bool` | Shared option: use natural row width. |
| `Fill` | `bool` | Shared option: grow into spare column height. |
| `Disabled` | `bool` | Shared option: start disabled. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |
| `Initial` | `map[string]any` | Shared option: initial motion values. |
| `Animate` | `map[string]any` | Shared option: target motion values. |
| `Transition` | `map[string]any` | Shared option: motion transition settings. |

## Examples

### Vertical scrollbar

Use the default orientation and visible interval.

::: example scrollbar
:::

### Horizontal scrollbar

Change orientation and narrow the visible interval.

::: example scrollbar alternate
:::
