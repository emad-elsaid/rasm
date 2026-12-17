# GraphNode

`ui/nodes` builds nodes with sockets, a widget body, canvas coordinates, and
optional change callbacks.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `title` | `string` | Node header text. |
| `Inputs` | `[]nodes.Socket` | Name, type, optional input value. |
| `Outputs` | `[]nodes.Socket` | Name and type. |
| `Location` | `[2]float64` | Canvas position. |
| `Width` | `float64` | Node width; defaults to 140. |
| `Kind` | `string` | Header color key; unknown uses fallback. |
| `Color` | `*core.Color` | Explicit color overrides `Kind`. |
| `Collapsed` | `bool` | Starts with the node collapsed. |
| `Body` | `*kit.Node` | Optional widget or layout between the output and input sockets. |
| `OnChange` | `func(*kit.Node, string, any)` | Node change callback. |

Construct with `nodes.GraphNode(title, nodes.GraphNodeOpts{...})`.
Use `ui.Column` to stack several widgets in the body. Each widget uses its
own callbacks. The editor fits the body to the node width, measures its
height and hides it when the node collapses. Drag the header to move the node.

Helpers include
`GraphNodeLocation`, `SetGraphNodeLocation`, `GraphNodeInputs`,
`GraphNodeOutputs`, `GraphNodeInputValue`,
`SetGraphNodeSelected`, and `SetGraphNodeCollapsed`.

## Passing values through sockets

Give a widget the output's `Set` function and put its `Socket` on the node.
The receiving node only needs an input callback.

```go
factor := nodes.Output[float64]("Factor")
factor.Set(5)
source := nodes.GraphNode("Scale", nodes.GraphNodeOpts{
    Outputs: []nodes.Socket{factor.Socket},
    Body: widgets.NumberSlider("Scale", 5, widgets.NumberOpts{
        OnChange: factor.Set,
    }),
})
label := widgets.Label("Disconnected")
display := nodes.GraphNode("Result", nodes.GraphNodeOpts{
    Location: [2]float64{220, 0},
    Inputs: []nodes.Socket{
        nodes.Input("Factor", func(v float64) {
            label.SetLabel(fmt.Sprintf("%.2f", v))
        }, 1.0),
    },
    Body: label,
})
editor := nodes.NodeEditor([]*kit.Node{source, display}, nodes.NodeEditorOpts{
    Links: []nodes.NodeLink{{From: source, To: display}},
})
```

- Connecting delivers the latest value immediately, initially the zero value of `T`.
- `Set` synchronously updates every connected input on the UI thread.
  A recursive `Set` on an output already delivering a value is ignored.
- Disconnecting delivers the input's optional default (`1.0` here), otherwise the zero value.
- Typed sockets connect only to the same Go type, including functions and custom types.
  `Socket.Type` controls the visual color. Plain `Socket` literals connect to other plain sockets.

The [material demo](../#material) sends a texture function and a color palette to its preview.

## Examples

### Value and math nodes

Shows socket values and a dropdown control on a converter node.

::: example graph-node
:::

### Collapsed color node

Changes the kind and width, and starts with the node collapsed.

::: example graph-node alternate
:::
