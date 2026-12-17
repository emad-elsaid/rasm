# NormalBall

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides a direction picker drawn
as a lit sphere. Drag the sphere to aim it.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Accessibility label; currently not displayed. |
| `value` | `[3]float64` | Initial direction; normalized by the component. |
| `Size` | `*float64` | Widget size; nil keeps the default of 4 units. |
| `OnChange` | `func([3]float64)` | Called with the normalized direction. |
| `Opt` | `kit.Opt` | Shared description, sizing, visibility, events, and motion options. |

## Examples

### A compact direction picker

Choose a direction by dragging the sphere.

::: example editor-normal-ball
:::

### A larger direction picker

The larger sphere gives more room to manipulate the direction.

::: example editor-normal-ball alternate
:::
