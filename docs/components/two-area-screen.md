# Two-area screen

`TwoAreaScreen` is a convenience wrapper around `Screen` for exactly
two areas. The arguments are in visual order selected by the axis and
factor.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Axis` | `int` | `AxisV` places areas side by side. `AxisH` stacks them. |
| `Factor` | `float32` | First area's share. Invalid values default to `0.5`. |
| `Saved` | `string` | Optional serialized layout to restore. |
| `ResizeOnly` | `bool` | Restrict operations to resizing edges. |
| `Transparent` | `bool` | Let the host draw region contents. |
| `OnArea` | `func(*screen.Area, int, int)` | Called for area events. |
| `OnWindow` | `func(*screen.Area)` | Runs when the user drags an area out. |
| `OnChange` | `func(string)` | Called with updated layout JSON. |

Pass these options in `screen.Opt`. `screen.New(opts, first, second)`
uses the same layout and callbacks as `Screen`.

## Examples

### Stacked areas

The timeline takes the top 70% and properties use the remainder.

::: example two-area-screen
:::

### Side-by-side areas

The alternate places the timeline on the left at 40% width.

::: example two-area-screen alternate
:::
