# `OrientationCube`

`github.com/emad-elsaid/rasm/widgets/orientationcube` provides a
Y-up camera control. Click a visible face to look from that axis toward the
origin, or drag to orbit. The empty corners pass input to the scene below.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `view` | `View` | Initial `Yaw` from +Z toward +X and `Pitch` toward +Y, in radians. |
| `Snap` | `float64` | Orbit increment in radians. Zero allows continuous rotation. Hold Shift to bypass. |
| `OnChange` | `func(View)` | Receives live camera changes and cancellation rollbacks. |
| `Opt` | `rasm.Opt` | Shared sizing, visibility, and event options. |

Read `cube.View()` or call `cube.SetView(view)` to synchronize silently.
Pitch stops at the poles. `view.Axes()` projects the three model axes
orthographically, with real coordinates to the right and imaginary down.

## Examples

### Face selection and orbit

Drag to reveal the opposite faces, then click a signed axis label.

::: example orientationcube
:::

### Synchronize a gizmo

Orbit in 15-degree steps to update the translation handles.

::: example orientationcube alternate
:::
