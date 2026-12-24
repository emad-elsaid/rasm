# Gizmo

`github.com/emad-elsaid/rasm/widgets/gizmo` edits a `Transform` with
red X, green Y, and blue Z handles. `New(value, opt)` centers the origin in
the widget. The identity transform has zero translation, zero rotation, and unit scale.
Nonpositive input scales default to one.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `Transform` | `Translation`, `Rotation`, and `Scale` each store three `float64` values in X, Y, Z order. `Rotation` uses radians. |
| `Mode` | `Mode` | Choose `Translate`, `Rotate`, `Scale`, or `Bounds`. The default is `Translate`. |
| `Axes` | `[3]complex128` | Projected unit vectors in pixels. The real part points right and the imaginary part points down. The default is `{1, -1i, 0}`. |
| `Size` | `[3]float64` | Unscaled box dimensions, default 80 per axis. |
| `Snap` | `float64` | Drag increments in model units, radians, or scale factors. Set `Snap` to zero to turn off snapping or hold Shift to bypass it temporarily. |
| `OnChange` | `func(Transform)` | Live edits, including restoration on cancellation. |
| `Opt` | `rasm.Opt` | Shared sizing, visibility, and event options. |

Place the control after the scene in a `frame.Frame`, giving both
`parent.SetChildLayout(g, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})`.
Only handles capture input. Use `SetTransform` for silent synchronization,
`SetAxes` for camera changes, and `SetMode(mode, step)` to switch tools.
The gizmo changes the selected angle. Your app composes the rotations.

## Examples

### Resize a selection

Drag the center to move, a side to change one dimension, or a corner to
resize both dimensions while keeping the opposite corner fixed.

::: example gizmo
:::

### Projected controls

Drag an arrow, ring, or square along the selected axis. In box mode, use
face centers for independent dimensions or pull a corner radially to
resize all dimensions before snapping.

::: example gizmo alternate
:::
