# Screen

A screen arranges editor areas in visual order. `AxisV` splits
left/right; `AxisH` splits top/bottom. `Factor` is the first area's
share. `s.Layout()` serializes the arrangement for restoration.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Axis` | `int` | `AxisV` (left/right) or `AxisH` (top/bottom). |
| `Factor` | `float32` | First area's share; defaults to `0.5` if invalid. |
| `Saved` | `string` | Serialized layout to restore when creating the screen. |
| `ResizeOnly` | `bool` | Restrict operations to resizing edges. |
| `Transparent` | `bool` | Let the host draw region contents. |
| `OnArea` | `func(*screen.Area, int, int)` | Called for area events. |
| `OnWindow` | `func(*screen.Area)` | Called when an area is dragged out. |
| `OnChange` | `func(string)` | Called with the updated layout JSON. |

`screen.NewScreenWith(opts, areas...)` takes area templates in visual order.
`s.SetLayout(saved)` returns false if restoration fails.

## Examples

### Vertical split

Two editor areas share the screen, with the first using 65%.

::: example screen
:::

### Horizontal split

The same editor areas are stacked, with the first using 35%.

::: example screen alternate
:::
