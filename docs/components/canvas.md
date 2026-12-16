# ui/widgets.Canvas

Creates a retained display-list canvas. Add or update drawing items with
`kit.CanvasAddItem`.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Opts` | `ui.Opts` | Shared component options, including `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, and `Hidden`. |
| `kit.CanvasItem.ID` | `int` | Item identifier used to update or remove the item. |
| `kit.CanvasItem.Type` | `int` | Item kind, such as `kit.ItemRect`, `kit.ItemText`, or `kit.ItemRoundrect`. |
| `kit.CanvasItem.Coords` | `[]float32` | Item coordinates in canvas units. |
| `kit.CanvasItem.Fill` | `[4]float32` | RGBA fill color with channels in the `0..1` range. |
| `kit.CanvasItem.Text` | `string` | Text for `kit.ItemText`. |
| `kit.CanvasItem.Size` | `float32` | Text size for `kit.ItemText`. |
| `kit.CanvasItem.Radius` | `float32` | Corner radius for rounded rectangles. |

## Examples

### Text and rounded rectangle

Add a background shape and label to the canvas.

::: example canvas
:::

### Contrasting card

Draw a differently colored, larger rounded rectangle.

::: example canvas alternate
:::
