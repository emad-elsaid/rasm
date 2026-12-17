// SPDX-License-Identifier: GPL-3.0-or-later

// Command graph-node defines graph nodes with typed sockets and controls.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region graph-node
	value := 0.5
	node := nodeedit.NewGraphNodeWith("Value", nodeedit.GraphNodeOpts{
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "input",
	})
	math := nodeedit.NewGraphNodeWith("Math", nodeedit.GraphNodeOpts{
		Inputs:   []nodeedit.Socket{{Name: "A", Type: "float", Value: &value}},
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{180, 0},
		Kind:     "converter",
		Body:     menus.NewDropdown("Mode", []string{"Add", "Multiply"}, "Add"),
	})
	// #endregion graph-node
	editor := nodeedit.NewNodeEditorWith([]*nodeedit.GraphNode{node, math}, nodeedit.NodeEditorOpts{Height: new(10.0)})
	example.Show("graph-node", 480, 280, editor)
}

func alternate() {
	// #region graph-node-alternate
	amount := 0.25
	node := nodeedit.NewGraphNodeWith("Tint", nodeedit.GraphNodeOpts{
		Inputs: []nodeedit.Socket{
			{Name: "Amount", Type: "float", Value: &amount},
		},
		Outputs: []nodeedit.Socket{
			{Name: "Color", Type: "color"},
		},
		Location:  [2]float64{0, 0},
		Width:     180,
		Kind:      "color",
		Collapsed: true,
	})
	// #endregion graph-node-alternate
	editor := nodeedit.NewNodeEditorWith([]*nodeedit.GraphNode{node}, nodeedit.NodeEditorOpts{Height: new(10.0)})
	example.Show("graph-node-alternate", 480, 280, editor)
}
