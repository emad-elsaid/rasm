# Two-area screen

Set `Areas` on `screen.Screen` to two `*area.Area` widgets in visual order.
Choose `Axis` for the split direction and `Factor` for the first area's share.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Axis` | `int` | `AxisV` places areas side by side. `AxisH` stacks them. |
| `Factor` | `float32` | First area's share. Invalid values default to `0.5`. |
| `Saved` | `string` | Optional serialized layout to restore. |
| `EdgesOnly` | `bool` | Restrict operations to resizing edges. |
| `HostContent` | `bool` | Let the host draw region contents. |
| `OnArea` | `func(*area.Area, int, int)` | Called for area events. |
| `OnWindow` | `func(*area.Area)` | Runs when the user drags an area out. |
| `OnChange` | `func(string)` | Called with updated layout JSON. |

## Examples

### Stacked areas

The timeline takes the top 70% and properties use the remainder.

::: example two-area-screen
:::

### Side-by-side areas

The alternate places the timeline on the left at 40% width.

::: example two-area-screen alternate
:::
