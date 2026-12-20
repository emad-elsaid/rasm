# Gizmo

`github.com/emad-elsaid/bui-go/kit/widgets/gizmo` edits a `Transform` with
red X, green Y and blue Z handles. `New(value, opt)` centers the origin in
the widget. Zero translation and rotation with unit scale is the identity;
nonpositive input scales default to one.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `Transform` | `Translation`, `Rotation` (radians) and `Scale` are XYZ triples of `float64`. |
| `Mode` | `Mode` | `Translate` (default), `Rotate`, `Scale` or `Bounds`. |
| `Axes` | `[3]complex128` | Projected unit vectors in pixels (real right, imaginary down). Defaults to `{1, -1i, 0}`. |
| `Size` | `[3]float64` | Unscaled box dimensions, default 80 per axis. |
| `Snap` | `float64` | Drag increments in model units, radians or scale factors. Zero disables snapping; hold Shift to bypass. |
| `OnChange` | `func(Transform)` | Live edits, including restoration on cancellation. |
| `Opt` | `kit.Opt` | Shared sizing, visibility and event options. |

Place the control after the scene in a `frame.Frame`, giving both
`kit.Geom{Manager: kit.GeomPlace, Relwidth: 1, Relheight: 1}`.
Only handles capture input. Use `SetTransform` for silent synchronization,
`SetAxes` for camera changes and `SetMode(mode, step)` to switch tools.
Rotation edits the selected angle; the application composes rotations.

## Examples

### Resize a selection

Drag the center to move, a side to change one dimension, or a corner to
resize both dimensions while keeping the opposite corner fixed.

::: example gizmo
:::

### Projected controls

Drag an arrow, ring or square along the selected axis. In box mode, use
face centers for independent dimensions or pull a corner radially to
resize all dimensions before snapping.

::: example gizmo alternate
:::
