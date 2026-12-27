# Grid view {#gridview}

`github.com/emad-elsaid/rasm/widgets/gridview` provides a preview-tile grid.
`value` selects a tile by index. Double-click a tile or press Return to activate it.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `items` | `[]gridview.GridItem` | Each tile has a label and an optional icon or color. Specify the color with red, green, blue, and alpha values. |
| `value` | `int` | Initially selected item index. |
| `Tile` | `float64` | Tile size in widget units. The default is 4. |
| `Rows` | `float64` | Grid height in tile rows. The default is 2. |
| `OnChange` | `func(index int)` | Called when selection changes. |
| `OnActivate` | `func(index int)` | Called on tile activation. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |

Construct with `gridview.New(items, value, gridview.Opt{...})`.
A tile shows its color only when the alpha value is greater than zero. Otherwise, it shows its icon.
Use `grid.Tiles()` and `grid.SetTiles(items)` to read or replace tiles.
`grid.TileRect(i)` returns the bounds of tile `i`. Edit the copy from `grid.Colors()` and call `grid.SetColors(palette)` to apply it.

## Examples

### Preview grid

Shows icon and colored preview tiles.

::: example grid-basic
:::

### Larger material tiles

Changes the tile dimensions and selection in a colored material grid.

::: example grid-basic alternate
:::
