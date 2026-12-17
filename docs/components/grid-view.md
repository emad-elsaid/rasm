# GridView

`github.com/emad-elsaid/bui-go/kit/widgets/lists` provides a preview-tile grid.
The value is an item index; double-click or Return activates a tile.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `items` | `[]lists.GridItem` | Label, optional icon or RGBA color. |
| `value` | `int` | Initially selected item index. |
| `Tile` | `float64` | Tile size in widget units; defaults to 4. |
| `Rows` | `float64` | Tile rows of height; defaults to 2. |
| `OnChange` | `func(index int)` | Called when selection changes. |
| `OnActivate` | `func(index int)` | Called on tile activation. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `lists.NewGridView(items, value, lists.GridViewOpts{...})`.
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
