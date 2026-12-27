# Normal ball {#normalball}

Use `normal.New` from `widgets/normal` to pick a direction.
Drag the lit sphere to aim it.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Accessibility label. The widget hides it from view. |
| `value` | `[3]float64` | Initial direction. The widget normalizes this vector. |
| `Size` | `*float64` | Widget size in units. The default is 4 for `nil`. |
| `OnChange` | `func([3]float64)` | Called with the normalized direction. |
| `Opt` | `rasm.Opt` | Shared description, visibility, and event options. |

Read the direction with `ball.Value()`. Call `ball.SetValue(direction)` to normalize the vector and notify listeners.
`ball.Size()` returns the size in widget units.

## Examples

### A compact direction picker

Choose a direction by dragging the sphere.

::: example editor-normal-ball
:::

### A larger direction picker

The larger sphere gives more room to manipulate the direction.

::: example editor-normal-ball alternate
:::
