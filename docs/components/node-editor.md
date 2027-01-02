# `NodeEditor`

`widgets/nodeeditor` creates a pan-and-zoom canvas. Drag headers to move nodes,
connect sockets, or drag links away to unlink. Drag with the middle mouse button to pan.
Scroll to zoom.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Nodes` | `[]*graphnode.GraphNode` | Graph nodes displayed on the canvas. |
| `Links` | `[]nodeeditor.NodeLink` | Initial socket connections. |
| `HeightUnits` | `float32` | Natural height in units. Defaults to 14 for embedded editors. |
| `OnLinks` | `func([]nodeeditor.NodeLink)` | Called after link changes. |
| `OnDelete` | `func([]*graphnode.GraphNode)` | Handles deletion. With `nil`, the editor removes the nodes. |
| `Disabled`, `Hidden` | `bool` | turn off input or hide the widget. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |

`NodeLink` uses `From`/`To` node pointers and `Out`/`In` socket indexes.
You can also identify nodes by `FromIndex`/`ToIndex`. Programmatic helpers include
`nodeeditor.NodeLinks`, `nodeeditor.SetNodeEditorLinks`, `editor.Zoom()`, and `editor.SetZoom(z)`.

With the default height, a root editor fills the window's inner viewport.
An explicit `HeightUnits` also applies to a root editor.
The initial view and `ViewAll` center the nodes with a small margin, with a maximum zoom of 1.
Zoom changes the view without changing node positions or widths.

`Input[T]` and `Output[T]` connect only when their Go types match exactly.
Built-in floats, signed integers, booleans, and their aliases get socket colors
automatically. For defined types such as `type Gain float64`, set the socket's
`Type` to `"float"` for the same color. Styling doesn’t change compatibility.

## Examples

### Connected node graph

Shows value, math, and output nodes connected on a canvas.

::: example node-editor
:::

### Compact graph

Uses a smaller canvas with a collapsed output node.

::: example node-editor alternate
:::
