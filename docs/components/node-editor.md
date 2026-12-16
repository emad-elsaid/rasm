# NodeEditor

`ui/nodes` creates a pan-and-zoom canvas. Drag headers to move nodes,
connect sockets, or drag links away to unlink. Middle mouse pans;
wheel zooms.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `nodes` | `[]*kit.Node` | Graph nodes displayed on the canvas. |
| `Links` | `[]nodes.NodeLink` | Initial socket connections. |
| `Height` | `*float64` | Natural height in units; defaults to 14. |
| `OnLinks` | `func([]nodes.NodeLink)` | Called after link changes. |
| `OnDelete` | `func([]*kit.Node)` | Deletion; nil removes nodes. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| Motion props | `map[string]any` | Initial, animate, transition. |

Construct with `nodes.NodeEditor(nodes, nodes.NodeEditorOpts{...})`.
`NodeLink` uses `From`/`To` node pointers and `Out`/`In` socket indexes;
alternatively use `FromIndex`/`ToIndex`. Programmatic helpers include
`NodeEditorLinks`, `SetNodeEditorLinks`, `NodeEditorZoom`, and
`SetNodeEditorZoom`.

## Examples

### Connected node graph

Shows value, math, and output nodes connected on a canvas.

::: example node-editor
:::

### Compact graph

Uses a smaller canvas with a collapsed output node.

::: example node-editor alternate
:::
