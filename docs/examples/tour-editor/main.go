// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-editor builds a graph from value and math nodes.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-editor
	value := nodeedit.NewGraphNodeWith("Value", nodeedit.GraphNodeOpts{
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-180, 30},
		Kind:     "input",
	})
	node := nodeedit.NewGraphNodeWith("Math", nodeedit.GraphNodeOpts{
		Inputs: []nodeedit.Socket{
			{Name: "A", Type: "float"},
			{Name: "B", Type: "float"},
		},
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Body:     menus.NewDropdown("Mode", []string{"Add", "Multiply"}, "Add"),
	})
	editor := nodeedit.NewNodeEditorWith([]*nodeedit.GraphNode{value, node}, nodeedit.NodeEditorOpts{
		Height: new(10.0),
		Links: []nodeedit.NodeLink{
			{From: value, Out: 0, To: node, In: 0},
		},
	})
	// #endregion tour-editor
	example.Show("tour-editor", 700, 320, editor)
}
