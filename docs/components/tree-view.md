# TreeView

`kit/widgets/lists` provides an indexed outliner tree. Arrows expand rows;
double-click or `F2` renames. Toggle columns are clicked or dragged.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `roots` | `[]*lists.TreeItem` | Root rows and their descendants. |
| `Rows` | `int` | Visible rows; defaults to 8. |
| `Columns` | `[]string` | Toggle columns: hide, select, render, lock. |
| `OnChange` | `func(*TreeItem)` | Called after selection changes. |
| `OnToggle` | `func(*TreeItem, string, bool)` | Toggle callback. |
| `OnRename` | `func(item *TreeItem, name string)` | Rename callback. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

`lists.NewTreeView(roots, lists.TreeViewOpts{...})` constructs the widget.
Unknown names use checkmark/X icons. Expand/collapse reports an empty
column name to `OnToggle`; this is not a toggle column. Programmatic
helpers include `TreeViewRoots`, `SetTreeViewRoots`, `SelectedTreeItem`,
`TreeRowAt`, and `SelectTreeItem`.

## Examples

### Outliner tree

Shows nested scene items with hide and render toggles.

::: example tree-basic
:::

### Workspace tree

Uses selection and lock columns with a different hierarchy.

::: example tree-basic alternate
:::
