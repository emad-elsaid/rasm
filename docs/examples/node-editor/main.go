// SPDX-License-Identifier: GPL-3.0-or-later

// Command node-editor connects value and math nodes in an editor.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region node-editor
	in := 0.5
	value := uinodes.GraphNode("Value", uinodes.GraphNodeOpts{
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-220, 40},
		Kind:     "input",
	})
	math := uinodes.GraphNode("Math", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Controls: []uinodes.Control{
			{
				Kind: "dropdown", Label: "Mode",
				Options: []string{"Add", "Multiply"}, Index: 0,
			},
		},
	})
	out := uinodes.GraphNode("Output", uinodes.GraphNodeOpts{
		Inputs:   []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{220, 40},
		Kind:     "output",
	})
	editor := uinodes.NodeEditor(
		[]*kit.Node{value, math, out},
		uinodes.NodeEditorOpts{
			Height: new(12.0),
			Links: []uinodes.NodeLink{
				{From: value, Out: 0, To: math, In: 0},
				{From: math, Out: 0, To: out, In: 0},
			},
		},
	)
	app := ui.NewWith("Node editor", [2]int{760, 340}, ui.AppOpts{
		Padding: new(12),
		Spacing: new(8),
	}, editor)
	// #endregion node-editor
	example.Run(app)
}

func alternate() {
	// #region node-editor-alternate
	value := 1.0
	source := uinodes.GraphNode("Constant", uinodes.GraphNodeOpts{
		Outputs: []uinodes.Socket{
			{Name: "Value", Type: "float"},
		},
		Location: [2]float64{-180, 20},
		Kind:     "input",
		Width:    160,
	})
	result := uinodes.GraphNode("Result", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "Input", Type: "float", Value: &value},
		},
		Location:  [2]float64{80, 20},
		Kind:      "output",
		Collapsed: true,
	})
	editor := uinodes.NodeEditor(
		[]*kit.Node{source, result},
		uinodes.NodeEditorOpts{Height: new(10.0)},
	)
	app := ui.NewWith(
		"Compact node editor", [2]int{680, 300},
		ui.AppOpts{Padding: new(16), Spacing: new(10)}, editor,
	)
	// #endregion node-editor-alternate
	example.Run(app)
}
