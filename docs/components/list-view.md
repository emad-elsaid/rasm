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
| `Icons` | `[]icons.Icon` | Optional icons parallel to `items`. |
| `OnChange` | `func(index int)` | Called with the selected index. |
| `OnRename` | `func(index int, name string)` | Called after rename. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |

`list.New(items, value, list.Opt{...})` constructs the
widget. Set `Rows`, `Icons`, or callbacks in its options.
Treat `view.Items` as read-only on a mounted list.
Call `view.SetItems(items)` to replace the labels and keep the selection in range.
This call cancels any pending rename without calling `OnRename`, even if the labels match.
Read the current state with `list.ViewItems`, `list.Scroll`, and `list.Editing`.

## Examples

### Basic indexed list

Shows a list with per-row icons and an initial selection.

::: example list-basic
:::

### Alternate list contents

Changes the visible items, icons, and initially selected row.

::: example list-basic alternate
:::
