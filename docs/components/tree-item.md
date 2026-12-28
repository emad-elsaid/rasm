# `tree.Node`

`github.com/emad-elsaid/rasm/widgets/tree` represents each tree row as a
`tree.Node`. Each row can carry a payload and named toggle state.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `string` | Row text. |
| `Children` | `[]*tree.Node` | Nested rows in display order. |
| `Collapsed` | `bool` | Hide the children. Rows start open by default. |
| `Icon` | `icons.Icon` | Icon beside the label. |
| `Values` | `[]string` | Text for extra columns. |
| `Data` | `any` | App data for this row. |
| `Toggles` | `map[string]bool` | Toggle states by column name. |

Use `SetExpanded` to open or close a branch and `IsExpanded` to read its state.
Use `Add` to move children into a branch and `Clear` to detach them.
After editing fields directly, call `Redraw` on the tree to refresh the visible rows.

## Examples

### Scene tree item

Builds a root with an icon and a child carrying data and toggle state.

::: example tree-item
:::

### Collapsible asset item

Opens a collapsed branch with `SetExpanded`.

::: example tree-item alternate
:::
