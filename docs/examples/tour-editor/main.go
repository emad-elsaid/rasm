// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-editor builds a graph from value and math nodes.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
)

func main() {
	// #region tour-editor
	value := uinodes.GraphNode("Value", uinodes.GraphNodeOpts{
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-180, 30},
		Kind:     "input",
	})
	node := uinodes.GraphNode("Math", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "A", Type: "float"},
			{Name: "B", Type: "float"},
		},
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Controls: []uinodes.Control{
			{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
		},
	})
	editor := uinodes.NodeEditor([]*kit.Node{value, node}, uinodes.NodeEditorOpts{
		Height: new(10.0),
		Links: []uinodes.NodeLink{
			{From: value, Out: 0, To: node, In: 0},
		},
	})
	// #endregion tour-editor
	example.Show("tour-editor", 700, 320, editor)
}
