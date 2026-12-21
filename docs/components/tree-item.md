# `tree.Item`

`github.com/emad-elsaid/rasm/widgets/tree` represents each tree row as a
`tree.Node`. Each row can carry a payload and named toggle state.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Text displayed for the row. |
| `opts` | `tree.NodeOpts` | Icon, data, toggles, expansion. |
| `children` | `...*tree.Node` | Nested rows. |

Use `tree.Item(label, opts, children...)`. Nil `Expanded` means
default open. `Add` appends children and returns its sole child when one
exists. Otherwise, it returns the parent.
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
