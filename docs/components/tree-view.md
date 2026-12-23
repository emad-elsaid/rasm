# Tree view {#treeview}

Use `tree.New` from `widgets/tree` to display nested rows. Click an arrow to expand a row.
Double-click or press `F2` to rename it. Click or drag in a toggle column.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `roots` | `[]*tree.Node` | Root rows and their descendants. |
| `Rows` | `int` | Visible rows. Defaults to 8. |
| `Columns` | `[]string` | Toggle columns: hide, select, render, lock. |
| `OnChange` | `func(*tree.Node)` | Called after selection changes. |
| `OnToggle` | `func(*tree.Node, string, bool)` | Toggle callback. |
| `OnRename` | `func(item *tree.Node, name string)` | Rename callback. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: turn off input or hide the widget. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

`tree.New(roots, tree.Opt{...})` constructs the widget.
Unknown names use checkmark/X icons. When a row expands or collapses,
`OnToggle` receives an empty column name instead of a toggle column name.

Use `tree.Roots` and `tree.SetRoots` to read or replace the roots.
Each row belongs to one tree. Adding a row to another tree moves it there.
`tree.Row` returns a visible item by index. `tree.Selected` returns the current
selection, and `tree.SelectTreeItem` selects an item and returns its row index.

## Examples

### Outliner tree

Shows nested scene items with hide and render toggles.

::: example tree-basic
:::

### Workspace tree

Uses selection and lock columns with a different hierarchy.

::: example tree-basic alternate
:::
