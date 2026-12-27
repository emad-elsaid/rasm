# Normal ball {#normalball}

Use `normal.New` from `widgets/normal` to pick a direction.
Drag the lit sphere to aim it.
The center points toward you along +Z. At the rim, Z is zero.
The ball ignores input when its diameter is four pixels or less.

Each drag that changes the direction adds one undo step on release.
Canceling restores the starting direction and keeps your redo steps.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Accessibility label. The widget hides it from view. |
| `value` | `[3]float64` | Initial direction. The widget normalizes this vector. |
| `Size` | `*float64` | Widget size in units. The default is 4 for `nil`. |
| `OnChange` | `func([3]float64)` | Receives the current direction. |
| `Opt` | `rasm.Opt` | Shared description, visibility, and event options. |

## Set a direction

`normal.New` and `ball.SetValue` normalize the vector and preserve negative Z.
Both use +Z for a zero vector or a vector with infinite or NaN components.
Read the direction with `ball.Value()`.
`ball.Size()` returns the size in widget units.

| Operation | Notification |
|---|---|
| `normal.New` or `SetColor` | None. |
| `ball.SetValue` | Reports a change in direction through the context. When detached, only the local handler receives the event. |
| `SetValueColor`, pointer input, cancellation, undo, or redo | Sends a change event when the stored value changes and the widget has a context. |

`SetColor` and `SetValueColor` store signed components without normalization.
Both ignore values with infinite or NaN components.

## Examples

### A compact direction picker

Choose a direction by dragging the sphere.

::: example editor-normal-ball
:::

### A larger direction picker

The larger sphere gives more room to manipulate the direction.

::: example editor-normal-ball alternate
:::
