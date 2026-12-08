# Node Editor

The node editor is Blender's `space_node`: a pan/zoom canvas with draggable
nodes, sockets and links.

::: example node-editor
:::

## Graph node

```go
in := 0.5

value := ui.GraphNode("Value", ui.GraphNodeOpts{
	Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
	Location: [2]float64{-220, 40},
	Kind:     "input",
})

math := ui.GraphNode("Math", ui.GraphNodeOpts{
	Inputs: []ui.Socket{
		{Name: "A", Type: "float", Value: &in},
		{Name: "B", Type: "float", Value: &in},
	},
	Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
	Location: [2]float64{0, 0},
	Kind:     "converter",
	Controls: []ui.Control{
		{Kind: "button", Label: "Run"},
		{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
	},
	OnChange: func(node *kit.Node, what string, value any) {
		fmt.Println(node.Label, what, value)
	},
})

out := ui.GraphNode("Output", ui.GraphNodeOpts{
	Inputs:   []ui.Socket{{Name: "Value", Type: "float"}},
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
editor := ui.NodeEditor([]*kit.Node{value, math, out}, ui.NodeEditorOpts{
	Height: ui.Ptr(10.0),
	Links: []ui.NodeLink{
		{From: value, Out: 0, To: math, In: 0},
		{From: math, Out: 0, To: out, In: 0},
	},
	OnLinks: func(links []ui.NodeLink) {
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
nodes := ui.NodeEditorNodes(editor)
links := ui.NodeEditorLinks(editor)
selected := ui.NodeEditorSelected(editor)

ui.NodeEditorAddNode(editor, node)
ui.NodeEditorInsert(editor, 0, node)
ui.NodeEditorRemoveNode(editor, node)
ui.NodeEditorReplace(editor, old, node)
ui.SetNodeEditorLinks(editor, links)
ui.NodeEditorViewAll(editor)
ui.SetNodeEditorZoom(editor, 1.5)
zoom := ui.NodeEditorZoom(editor)
```

Node data:

```go
values := ui.GraphNodeInputValue(node, 0)
control := ui.GraphNodeControlValue(node, 0)
x, y := ui.GraphNodeLocation(node)
```

## Next

- [Editors and Templates](/guide/editors)
- [Screens and Areas](/guide/screens)
