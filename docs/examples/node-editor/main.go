// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region node-editor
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
			{Kind: "dropdown", Label: "Mode", Options: []string{"Add", "Multiply"}, Index: 0},
		},
	})
	out := ui.GraphNode("Output", ui.GraphNodeOpts{
		Inputs:   []ui.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{220, 40},
		Kind:     "output",
	})
	editor := ui.NodeEditor([]*kit.Node{value, math, out}, ui.NodeEditorOpts{
		Height: ui.Ptr(12.0),
		Links: []ui.NodeLink{
			{From: value, Out: 0, To: math, In: 0},
			{From: math, Out: 0, To: out, In: 0},
		},
	})
	app := ui.NewApp("Node editor", [2]int{760, 340}, ui.AppOpts{
		Padding: ui.Ptr(12),
		Spacing: ui.Ptr(8),
	}, editor)
	// #endregion node-editor
	example.Run(app, "node-editor", 760, 340)
}
