// SPDX-License-Identifier: GPL-3.0-or-later

// Command graph-node defines graph nodes with typed sockets and controls.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region graph-node
	value := 0.5
	node := uinodes.GraphNode("Value", uinodes.GraphNodeOpts{
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "input",
	})
	math := uinodes.GraphNode("Math", uinodes.GraphNodeOpts{
		Inputs:   []uinodes.Socket{{Name: "A", Type: "float", Value: &value}},
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{180, 0},
		Kind:     "converter",
		Body:     widgets.Dropdown("Mode", []string{"Add", "Multiply"}, "Add"),
	})
	// #endregion graph-node
	editor := uinodes.NodeEditor([]*kit.Node{node, math}, uinodes.NodeEditorOpts{Height: new(10.0)})
	example.Show("graph-node", 480, 280, editor)
}

func alternate() {
	// #region graph-node-alternate
	amount := 0.25
	node := uinodes.GraphNode("Tint", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "Amount", Type: "float", Value: &amount},
		},
		Outputs: []uinodes.Socket{
			{Name: "Color", Type: "color"},
		},
		Location:  [2]float64{0, 0},
		Width:     180,
		Kind:      "color",
		Collapsed: true,
	})
	// #endregion graph-node-alternate
	editor := uinodes.NodeEditor([]*kit.Node{node}, uinodes.NodeEditorOpts{Height: new(10.0)})
	example.Show("graph-node-alternate", 480, 280, editor)
}
