# Tree view {#treeview}

Use `tree.Tree` from `widgets/tree` to display nested rows. Click an arrow to expand a row.
Double-click or press `F2` to rename it. Click or drag in a toggle column.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Roots` | `[]*tree.Node` | Root rows and their descendants. |
| `Rows` | `int` | Visible rows. Defaults to 8. |
| `Columns` | `[]string` | Names of the toggle columns. |
| `OnChange` | `func(*tree.Node)` | Called after selection changes. |
| `OnToggle` | `func(*tree.Node, string, bool)` | Toggle callback. |
| `OnRename` | `func(item *tree.Node, name string)` | Rename callback. |
| `Disabled`, `Hidden` | `bool` | turn off input or hide the widget. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |

Declare each row as a [`tree.Node`](./tree-item) and nest its children in `Children`.
Unknown names use checkmark/X icons. When a row expands or collapses,
`OnToggle` receives an empty column name instead of a toggle column name.

Use `view.RootNodes()` to copy the root list and `view.SetRoots(roots)` to replace it.
Each row belongs to one tree. Adding a row to another tree moves it there.

`view.Row(i)` returns a visible item. `view.Selected()` returns the current selection.
`view.Select(item)` selects silently and returns the visible row index. It returns `-1` in three cases:

- A hidden node becomes the selection without opening its ancestors.
- `nil` clears the selection.
- A detached node or a node from another tree leaves the selection unchanged.

`Reveal` also clears the selection for `nil` and ignores nodes outside the tree.
To select a visible row and notify listeners, call `view.SetValue(i)`.

Use `view.Reveal(item)` to select silently, open the item's ancestors, and scroll to it.
`view.ScrollRowIntoView(i)` scrolls without changing selection and ignores out-of-range indices.

## Accessibility

Screen readers can expand and collapse branches. Each visible row reports its
depth in `a11y.Node.Level`. Roots start at level 1. Children keep their level
when their parents scroll out of view.

## Examples

### Outliner tree

Shows nested scene items with hide and render toggles.

::: example tree-basic
:::

### Workspace tree

Uses selection and lock columns with a different hierarchy.

::: example tree-basic alternate
:::
