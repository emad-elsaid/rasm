# List view {#listview}

`github.com/emad-elsaid/rasm/widgets/list` provides an indexed list view.
`value` selects a row by index. Scroll with the wheel and select a row with the arrow keys.
Double-click a row or press `F2` to rename it.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `items` | `[]string` | Visible item labels. |
| `value` | `int` | Initially selected item index. |
| `Rows` | `int` | Visible row count. The default is 5. |
| `Icons` | `[]*icons.Icon` | Optional icons parallel to `items`. |
| `OnChange` | `func(index int)` | Called with the selected index. |
| `OnRename` | `func(index int, name string)` | Called after rename. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

`list.New(items, value, list.Opt{...})` constructs the
widget. Set `Rows`, `Icons`, or callbacks in its options. Helpers:
`list.ViewItems`, `SetListViewItems`, `list.Scroll`, and `list.Editing`.

## Examples

### Basic indexed list

Shows a list with per-row icons and an initial selection.

::: example list-basic
:::

### Alternate list contents

Changes the visible items, icons, and initially selected row.

::: example list-basic alternate
:::
