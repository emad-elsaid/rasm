# Screen

A screen arranges editor areas in visual order. `AxisV` places areas
side by side. `AxisH` stacks them vertically. `Factor` is the first area's
share. `s.SaveLayout()` serializes the arrangement for restoration.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Areas` | `[]*area.Area` | Initial areas in visual order. |
| `Axis` | `int` | `AxisV` places areas side by side. `AxisH` stacks them. |
| `Factor` | `float32` | First area's share. Invalid values default to `0.5`. |
| `Saved` | `string` | Serialized layout to restore when creating the screen. |
| `EdgesOnly` | `bool` | Restrict operations to resizing edges. |
| `HostContent` | `bool` | Let the host draw region contents. |
| `OnArea` | `func(*area.Area, int, int)` | Called for area events. |
| `OnWindow` | `func(*area.Area)` | Runs when the user drags an area out. |
| `OnChange` | `func(string)` | Called with the updated layout JSON. |

`s.SetLayout(saved)` returns false if restoration fails.

## Examples

### Vertical split

Two editor areas share the screen, with the first using 65%.

::: example screen
:::

### Horizontal split

The screen stacks the same areas. The first takes 35% of the height.

::: example screen alternate
:::
