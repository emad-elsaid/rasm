# `canvas.Canvas`

Creates a retained display-list canvas. Use `AddItem` to append an item,
`SetItem` to replace it by ID, or `PutItem` to update it by index.

For `canvas.ItemImage`, supply either a borrowed `Pixmap` or straight `RGBA`
bytes with dimensions `IW` and `IH`. Canvas copies the coordinates and converts
the bytes on each update. When you change a pixmap in place, increment `Frame`
before calling `PutItem` to request a repaint. If the pixmap uses a nonzero
`Key`, also assign a new key with `gpu.NewPixmapKey()` to refresh cached pixels.

To place a child widget, call `view.Add(child)` and then
`view.SetChildLayout(child, frame.Item{Manager: frame.GeomPlace, X: 8, Y: 12})`.
The coordinates follow the canvas as it scrolls. Pass `frame.Item{}` to remove
the placement. Canvas rejects pack and grid rules.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `canvas.Canvas.BackgroundColor` | `color.NRGBA` | Fill behind the items. Zero alpha leaves the canvas transparent. |
| `canvas.Item.ID` | `int` | Item identifier used to update or remove the item. |
| `canvas.Item.Type` | `int` | Item kind, such as `canvas.ItemRect`, `canvas.ItemText`, or `canvas.ItemRoundrect`. |
| `canvas.Item.Coords` | `[]float32` | Item coordinates in canvas units. |
| `canvas.Item.Fill` | `color.NRGBA` | Red, green, blue, and alpha values for the fill, each from 0 to 255. |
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
