// SPDX-License-Identifier: GPL-3.0-or-later

// Command node-editor connects value and math nodes in an editor.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region node-editor
	in := 0.5
	value := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{String: "Value"},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-220, 40},
		Kind:     "input",
	})
	math := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Math"},
		Inputs: []graphnode.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:      []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location:     [2]float64{0, 0},
		InitialWidth: 210,
		Kind:         "converter",
		Content:      rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: []string{"Add", "Multiply"}, Initial: "Add"}),
	})
	out := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{String: "Output"},
		Inputs:   []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{260, 40},
		Kind:     "output",
	})
	editor := rasm.Init(&nodeeditor.NodeEditor{
		HeightUnits: 12.0,
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: math, In: 0},
			{From: math, Out: 0, To: out, In: 0},
		},
		Nodes: []*graphnode.GraphNode{value, math, out},
	})
	a := app.New()
	window := a.NewWindowWith(
		"Node editor",
		[2]int{760, 340},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 12, Content: []rasm.Widget{editor}}),
	)
	// #endregion node-editor
	example.Run(window)
}

func alternate() {
	// #region node-editor-alternate
	value := 1.0
	source := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Constant"},
		Outputs: []graphnode.Socket{
			{Name: "Value", Type: "float"},
		},
		Location:     [2]float64{-180, 20},
		Kind:         "input",
		InitialWidth: 160,
	})
	result := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Result"},
		Inputs: []graphnode.Socket{
			{Name: "Input", Type: "float", Value: &value},
		},
		Location:  [2]float64{80, 20},
		Kind:      "output",
		Collapsed: true,
	})
	editor := rasm.Init(&nodeeditor.NodeEditor{HeightUnits: 10.0, Nodes: []*graphnode.GraphNode{source, result}})
	a := app.New()
	window := a.NewWindowWith(
		"Compact node editor", [2]int{680, 300},
		app.Opts{}, rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{editor}}),
	)
	// #endregion node-editor-alternate
	example.Run(window)
}
