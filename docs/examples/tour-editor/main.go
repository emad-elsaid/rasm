// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-editor
	value := ui.GraphNode("Value", ui.GraphNodeOpts{
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-180, 30},
		Kind:     "input",
	})
	node := ui.GraphNode("Math", ui.GraphNodeOpts{
		Inputs: []ui.Socket{
			{Name: "A", Type: "float"},
			{Name: "B", Type: "float"},
		},
		Outputs:  []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Controls: []ui.Control{
			{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
		},
	})
	editor := ui.NodeEditor([]*kit.Node{value, node}, ui.NodeEditorOpts{
		Height: ui.Ptr(10.0),
		Links: []ui.NodeLink{
			{From: value, Out: 0, To: node, In: 0},
		},
	})
	// #endregion tour-editor
	example.Show("tour-editor", 700, 320, editor)
}
