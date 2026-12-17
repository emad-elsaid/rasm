// SPDX-License-Identifier: GPL-3.0-or-later

// Command node-editor connects value and math nodes in an editor.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region node-editor
	in := 0.5
	value := nodeedit.NewGraphNodeWith("Value", nodeedit.GraphNodeOpts{
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-220, 40},
		Kind:     "input",
	})
	math := nodeedit.NewGraphNodeWith("Math", nodeedit.GraphNodeOpts{
		Inputs: []nodeedit.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Body:     menus.NewDropdown("Mode", []string{"Add", "Multiply"}, "Add"),
	})
	out := nodeedit.NewGraphNodeWith("Output", nodeedit.GraphNodeOpts{
		Inputs:   []nodeedit.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{220, 40},
		Kind:     "output",
	})
	editor := nodeedit.NewNodeEditorWith(
		[]*nodeedit.GraphNode{value, math, out},
		nodeedit.NodeEditorOpts{
			Height: new(12.0),
			Links: []nodeedit.NodeLink{
				{From: value, Out: 0, To: math, In: 0},
				{From: math, Out: 0, To: out, In: 0},
			},
		},
	)
	app := app.NewAppWith("Node editor", [2]int{760, 340}, app.AppOpts{
		Padding: new(12),
		Spacing: new(8),
	}, editor)
	// #endregion node-editor
	example.Run(app)
}

func alternate() {
	// #region node-editor-alternate
	value := 1.0
	source := nodeedit.NewGraphNodeWith("Constant", nodeedit.GraphNodeOpts{
		Outputs: []nodeedit.Socket{
			{Name: "Value", Type: "float"},
		},
		Location: [2]float64{-180, 20},
		Kind:     "input",
		Width:    160,
	})
	result := nodeedit.NewGraphNodeWith("Result", nodeedit.GraphNodeOpts{
		Inputs: []nodeedit.Socket{
			{Name: "Input", Type: "float", Value: &value},
		},
		Location:  [2]float64{80, 20},
		Kind:      "output",
		Collapsed: true,
	})
	editor := nodeedit.NewNodeEditorWith(
		[]*nodeedit.GraphNode{source, result},
		nodeedit.NodeEditorOpts{Height: new(10.0)},
	)
	app := app.NewAppWith(
		"Compact node editor", [2]int{680, 300},
		app.AppOpts{Padding: new(16), Spacing: new(10)}, editor,
	)
	// #endregion node-editor-alternate
	example.Run(app)
}
