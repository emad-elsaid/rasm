# NewTreeItem

`github.com/emad-elsaid/bui-go/kit/widgets/lists` represents each tree row as a
`TreeItem`, with an optional payload and named toggle state.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text displayed for the row. |
| `opts` | `lists.TreeItemOpts` | Icon, data, toggles, expansion. |
| `children` | `...*lists.TreeItem` | Nested rows. |

Use `lists.NewTreeItemWith(label, opts, children...)`. Nil `Expanded` means
default open. `Add` appends children and returns its sole child when one
exists; otherwise it returns the parent.
`SetExpanded`, `IsExpanded`, `Data`, and `Toggles` are helpers.

## Examples

### Scene tree item

Builds a root with an icon and a child carrying data and toggle state.

::: example tree-item
:::

### Collapsible asset item

Shows an explicit expansion option and a different child payload.

::: example tree-item alternate
:::
