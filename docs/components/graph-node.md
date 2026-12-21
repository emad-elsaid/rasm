# Graph node {#graphnode}

`widgets/graphnode` builds nodes with sockets, a widget body, canvas coordinates, and
optional change callbacks.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `title` | `string` | Node header text. |
| `Inputs` | `[]nodeeditor.Socket` | Name, type, optional input value. |
| `Outputs` | `[]nodeeditor.Socket` | Name and type. |
| `Location` | `[2]float64` | Canvas position. |
| `Width` | `float64` | Node width. The default is 140. |
| `Kind` | `string` | Header color key. Unknown keys use the fallback color. |
| `Color` | `*rasm.Color` | Explicit color overrides `Kind`. |
| `Collapsed` | `bool` | Starts with the node collapsed. |
| `Body` | `rasm.Widget` | Optional widget or layout between the output and input sockets. |
| `OnChange` | `func(*graphnode.GraphNode, string, any)` | Node change callback. |

Construct with `graphnode.New(title, graphnode.Opt{...})`.
Use `column.New` to stack several widgets in the body. Each widget uses its
own callbacks. The editor fits the body to the node width, measures its
height and hides it when the node collapses. Drag the header to move the node.

Helpers include
`node.Pos()`, `node.SetPos(x, y)`, `graphnode.Inputs`,
`graphnode.Outputs`, `graphnode.InputValue`,
`node.SetSelected(on)`, and `node.SetCollapsed(on)`.

## Passing values through sockets

Give a widget the output's `Set` function and put its `Socket` on the node.
The receiving node only needs an input callback.

```go
factor := nodeeditor.Output[float64]("Factor")
factor.Set(5)
source := graphnode.New("Scale", graphnode.Opt{
    Outputs: []nodeeditor.Socket{factor.Socket},
    Body: slider.New("Scale", 5, slider.Opt{
        OnChange: factor.Set,
    }),
})
label := label.New("Disconnected", label.Opt{})
display := graphnode.New("Result", graphnode.Opt{
    Location: [2]float64{220, 0},
    Inputs: []nodeeditor.Socket{
        nodeeditor.Input("Factor", func(v float64) {
            label.SetText(fmt.Sprintf("%.2f", v))
        }, 1.0),
    },
    Body: label,
})
editor := nodeeditor.New(nodeeditor.Opt{
    Links: []nodeeditor.NodeLink{{From: source, To: display}},
}, source, display)
```

- When you connect a socket, the output immediately sends its current value. Before the first `Set`, it sends the zero value of `T`.
- `Set` synchronously updates every connected input on the UI thread.
  An output ignores recursive `Set` calls while delivering a value.
- When you disconnect a socket, the input receives its default value, `1.0` in this example. Without a default, it receives the zero value.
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
