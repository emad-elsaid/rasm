# NodeEditor

`kit/widgets/nodeeditor` creates a pan-and-zoom canvas. Drag headers to move nodes,
connect sockets, or drag links away to unlink. Middle mouse pans;
wheel zooms.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `nodes` | `[]*graphnode.GraphNode` | Graph nodes displayed on the canvas. |
| `Links` | `[]nodeeditor.NodeLink` | Initial socket connections. |
| `Height` | `*float64` | Natural height in units; defaults to 14. |
| `OnLinks` | `func([]nodeeditor.NodeLink)` | Called after link changes. |
| `OnDelete` | `func([]*graphnode.GraphNode)` | Deletion; nil removes nodes. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `nodeeditor.New(nodeeditor.Opt{...}, nodes...)`.
`NodeLink` uses `From`/`To` node pointers and `Out`/`In` socket indexes;
alternatively use `FromIndex`/`ToIndex`. Programmatic helpers include
`nodeeditor.NodeEditorNodeLinks`, `nodeeditor.SetNodeEditorLinks`, `editor.Zoom()` and `editor.SetZoom(z)`.

`Input[T]` and `Output[T]` connect only when their Go types match exactly.
Built-in floats, signed integers, booleans and their aliases get socket colors
automatically. For defined types such as `type Gain float64`, set the socket's
`Type` to `"float"` for the same color. Styling does not change compatibility.

## Examples

### Connected node graph

Shows value, math, and output nodes connected on a canvas.

::: example node-editor
:::

### Compact graph

Uses a smaller canvas with a collapsed output node.

::: example node-editor alternate
:::
