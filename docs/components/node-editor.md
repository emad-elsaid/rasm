# NodeEditor

`kit/widgets/nodeedit` creates a pan-and-zoom canvas. Drag headers to move nodes,
connect sockets, or drag links away to unlink. Middle mouse pans;
wheel zooms.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `nodes` | `[]*nodeedit.GraphNode` | Graph nodes displayed on the canvas. |
| `Links` | `[]nodeedit.NodeLink` | Initial socket connections. |
| `Height` | `*float64` | Natural height in units; defaults to 14. |
| `OnLinks` | `func([]nodeedit.NodeLink)` | Called after link changes. |
| `OnDelete` | `func([]*nodeedit.GraphNode)` | Deletion; nil removes nodes. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `nodeedit.NewNodeEditorWith(nodes, nodeedit.NodeEditorOpts{...})`.
`NodeLink` uses `From`/`To` node pointers and `Out`/`In` socket indexes;
alternatively use `FromIndex`/`ToIndex`. Programmatic helpers include
`nodeedit.NodeEditorNodeLinks`, `nodeedit.SetNodeEditorLinks`, `editor.Zoom()` and `editor.SetZoom(z)`.

## Examples

### Connected node graph

Shows value, math, and output nodes connected on a canvas.

::: example node-editor
:::

### Compact graph

Uses a smaller canvas with a collapsed output node.

::: example node-editor alternate
:::
