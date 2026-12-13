# Node Editor

Feature examples use `github.com/emad-elsaid/bui-go/ui/nodes`.

The node editor is Blender's `space_node`: a pan/zoom canvas with draggable
nodes, sockets and links.

::: example node-editor
:::

## Graph node

```go
in := 0.5

value := nodes.GraphNode("Value", nodes.GraphNodeOpts{
	Outputs:  []nodes.Socket{{Name: "Value", Type: "float"}},
	Location: [2]float64{-220, 40},
	Kind:     "input",
})

math := nodes.GraphNode("Math", nodes.GraphNodeOpts{
	Inputs: []nodes.Socket{
		{Name: "A", Type: "float", Value: &in},
		{Name: "B", Type: "float", Value: &in},
	},
	Outputs:  []nodes.Socket{{Name: "Value", Type: "float"}},
	Location: [2]float64{0, 0},
	Kind:     "converter",
	Controls: []nodes.Control{
		{Kind: "button", Label: "Run"},
		{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
	},
	OnChange: func(node *kit.Node, what string, value any) {
		fmt.Println(node.Label, what, value)
	},
})

out := nodes.GraphNode("Output", nodes.GraphNodeOpts{
	Inputs:   []nodes.Socket{{Name: "Value", Type: "float"}},
	Location: [2]float64{220, 40},
	Kind:     "output",
})
```

`Location` is in canvas coordinates. `Kind` selects the header color; a
non-nil `Color` overrides it. Inputs may carry a default `Value`; linked inputs
use the link instead.

Controls are `"button"`, `"checkbox"` or `"dropdown"`. `OnChange` reports the
node, the control name and its value.

## Editor

```go
editor := nodes.NodeEditor([]*kit.Node{value, math, out}, nodes.NodeEditorOpts{
	Height: new(10.0),
	Links: []nodes.NodeLink{
		{From: value, Out: 0, To: math, In: 0},
		{From: math, Out: 0, To: out, In: 0},
	},
	OnLinks: func(links []nodes.NodeLink) {
		fmt.Println("links", len(links))
	},
	OnDelete: func(nodes []*kit.Node) {
		fmt.Println("deleted", len(nodes))
	},
})
```

Drag a node by its header, drag from an output socket to an input socket to
link, and drag a link away to unlink. The canvas pans with the middle mouse
button and zooms with the wheel.

## Programmatic API

```go
graphNodes := nodes.NodeEditorNodes(editor)
links := nodes.NodeEditorLinks(editor)
selected := nodes.NodeEditorSelected(editor)

nodes.NodeEditorAddNode(editor, node)
nodes.NodeEditorInsert(editor, 0, node)
nodes.NodeEditorRemoveNode(editor, node)
nodes.NodeEditorReplace(editor, old, node)
nodes.SetNodeEditorLinks(editor, links)
nodes.NodeEditorViewAll(editor)
nodes.SetNodeEditorZoom(editor, 1.5)
zoom := nodes.NodeEditorZoom(editor)
```

Node data:

```go
values := nodes.GraphNodeInputValue(node, 0)
control := nodes.GraphNodeControlValue(node, 0)
x, y := nodes.GraphNodeLocation(node)
```

## Next

- [Editors and Templates](/guide/editors)
- [Screens and Areas](/guide/screens)
