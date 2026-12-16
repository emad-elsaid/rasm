# GridView

`github.com/emad-elsaid/bui-go/ui/views` provides a preview-tile grid.
The value is an item index; double-click or Return activates a tile.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `items` | `[]views.GridItem` | Label, optional icon or RGBA color. |
| `value` | `int` | Initially selected item index. |
| `Tile` | `float64` | Tile size in widget units; defaults to 4. |
| `Rows` | `float64` | Tile rows of height; defaults to 2. |
| `OnChange` | `func(index int)` | Called when selection changes. |
| `OnActivate` | `func(index int)` | Called on tile activation. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| Motion props | `map[string]any` | Initial, animate, transition. |

Construct with `views.GridView(items, value, views.GridViewOpts{...})`.
A non-nil color takes precedence over its icon. Helpers include
`GridViewItems`, `SetGridViewItems`, and `GridTileRect`.

## Examples

### Preview grid

Shows icon and colored preview tiles.

::: example grid-basic
:::

### Larger material tiles

Changes the tile dimensions and selection in a colored material grid.

::: example grid-basic alternate
:::
