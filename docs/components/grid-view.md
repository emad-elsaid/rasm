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
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `gridview.New(items, value, gridview.Opt{...})`.
A non-nil color takes precedence over its icon. Helpers include
`gridview.Items`, `SetGridViewItems`, and `GridTileRect`.

## Examples

### Preview grid

Shows icon and colored preview tiles.

::: example grid-basic
:::

### Larger material tiles

Changes the tile dimensions and selection in a colored material grid.

::: example grid-basic alternate
:::
