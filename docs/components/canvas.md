# `canvas.New`

Creates a retained display-list canvas. Add or update drawing items with
`canvas.AddItem`.

To place a child widget, call `view.Add(child)` and then
`view.SetChildLayout(child, frame.Item{Manager: frame.GeomPlace, X: 8, Y: 12})`.
The coordinates follow the canvas as it scrolls. Pass `frame.Item{}` to remove
the placement. Canvas rejects pack and grid rules.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Opt` | `rasm.Opt` | Shared component options, including `Desc`, `Disabled`, and `Hidden`. |
| `canvas.Item.ID` | `int` | Item identifier used to update or remove the item. |
| `canvas.Item.Type` | `int` | Item kind, such as `canvas.ItemRect`, `canvas.ItemText`, or `canvas.ItemRoundrect`. |
| `canvas.Item.Coords` | `[]float32` | Item coordinates in canvas units. |
| `canvas.Item.Fill` | `[4]float32` | Red, green, blue, and alpha values for the fill, each from 0 to 1. |
| `canvas.Item.Text` | `string` | Text for `canvas.ItemText`. |
| `canvas.Item.Size` | `float32` | Text size for `canvas.ItemText`. |
| `canvas.Item.Radius` | `float32` | Corner radius for rounded rectangles. |

## Examples

### Text and rounded rectangle

Add a background shape and label to the canvas.

::: example canvas
:::

### Contrasting card

Draw a differently colored, larger rounded rectangle.

::: example canvas alternate
:::
