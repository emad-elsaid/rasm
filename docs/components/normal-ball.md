# Normal ball {#normalball}

Use `normal.Normal` from `widgets/normal` to pick a direction.
Drag the lit sphere to aim it.
The center points toward you along +Z. At the rim, Z is zero.
The ball ignores input when its diameter is four pixels or less.

History compares the starting and final directions at `float32` precision.
A change adds one undo step on release.
Canceling or dragging back to the starting direction restores the exact vector and keeps your redo steps.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Label` | `string` | Accessibility label. The widget hides it from view. |
| `Direction` | `[3]float64` | Current direction. `Init` normalizes the initial vector. |
| `HeightUnits` | `float32` | Widget size in units. Use zero for the default of 4 units. |
| `OnChange` | `func([3]float64)` | Receives the current direction. |

## Set a direction

`Init` and `ball.SetValue` normalize the vector and preserve negative Z.
Both use +Z for a zero vector or a vector with infinite or NaN components.
`ball.Size()` returns the size in widget units.
Read `ball.Value()` for the current vector, including during a drag or after undo.
Assign a unit vector directly to change the direction silently.

| Operation | Notification |
|---|---|
| `Init`, assignment, or `SetColor` | None. |
| `ball.SetValue` | Sends one change event when the normalized direction changes. A detached widget calls only its local handler. |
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
