# Graph node {#graphnode}

`widgets/graphnode` builds nodes with sockets, a widget body, canvas coordinates, and
optional change callbacks.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Node header text. |
| `SocketLabel` | `text.Text` | The editor reuses this widget for socket names and values. |
| `Inputs` | `[]graphnode.Socket` | Name, type, optional input value. |
| `Outputs` | `[]graphnode.Socket` | Name and type. |
| `Location` | `[2]float64` | Canvas position. |
| `InitialWidth` | `float64` | Fixed width in graph units. Zero selects automatic width. |
| `Kind` | `string` | Header color key. Unknown keys use the fallback color. |
| `BackgroundColor` | `color.NRGBA` | Header fill. `Init` uses `Kind` when this field is zero. |
| `Collapsed` | `bool` | Starts with the node collapsed. |
| `Content` | `rasm.Widget` | Optional widget or layout between the output and input sockets. |
| `OnChange` | `func(*graphnode.GraphNode, string, any)` | Node change callback. |

Use `column.Column` to stack several widgets in the body. Each widget uses its
own callbacks. The editor fits the body to the node width, measures its
height and hides it when the node collapses. Drag the header to move the node.

With `InitialWidth` zero, the node is at least 140 graph units wide and grows
to fit its title and socket names and values. A positive `InitialWidth` or a
call to `SetWidth` fixes the width at a minimum of 40 graph units. Text can
exceed the available space at a fixed width.
The header is at least 32 graph units high. Socket rows are at least 28 units
high, or taller for larger text, with 6-unit gaps. The body has a 12-unit
horizontal inset and 10-unit vertical padding.
Zoom scales the node's display, but leaves its graph position and width
unchanged.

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
source := rasm.Init(&graphnode.GraphNode{
	Label:   text.Text{String: "Scale"},
	Outputs: []graphnode.Socket{factor.Socket},
	Content: &slider.Slider{
		Label: text.Text{String: "Scale"}, Value: 5, OnChange: factor.Set,
	},
})
label := rasm.Init(&text.Text{String: "Disconnected"})
display := rasm.Init(&graphnode.GraphNode{
	Label:    text.Text{String: "Result"},
	Location: [2]float64{220, 0},
	Inputs: []graphnode.Socket{
		nodeeditor.Input("Factor", func(v float64) {
			label.SetText(fmt.Sprintf("%.2f", v))
		}, 1.0),
	},
	Content: label,
})
editor := rasm.Init(&nodeeditor.NodeEditor{
	Links: []nodeeditor.NodeLink{{From: source, To: display}},
	Nodes: []*graphnode.GraphNode{source, display},
})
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
