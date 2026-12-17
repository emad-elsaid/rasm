# ListView

`github.com/emad-elsaid/bui-go/kit/widgets/lists` provides an indexed list view.
Value is an index; wheel scrolls, arrows select, double-click or `F2`
renames.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `items` | `[]string` | Visible item labels. |
| `value` | `int` | Initially selected item index. |
| `Rows` | `int` | Visible row count; defaults to 5. |
| `Icons` | `[]string` | Optional icons parallel to `items`. |
| `OnChange` | `func(index int)` | Called with the selected index. |
| `OnRename` | `func(index int, name string)` | Called after rename. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

`lists.NewListView(items, value, lists.ListViewOpts{...})` constructs the
widget. Set `Rows`, `Icons`, or callbacks in its options. Helpers:
`ListViewItems`, `SetListViewItems`, `ListScroll`, and `ListEditing`.

## Examples

### Basic indexed list

Shows a list with per-row icons and an initial selection.

::: example list-basic
:::

### Alternate list contents

Changes the visible items, icons, and initially selected row.

::: example list-basic alternate
:::
