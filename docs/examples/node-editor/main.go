// SPDX-License-Identifier: GPL-3.0-or-later

// Command node-editor connects value and math nodes in an editor.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region node-editor
	in := 0.5
	value := graphnode.New("Value", graphnode.Opt{
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-220, 40},
		Kind:     "input",
	})
	math := graphnode.New("Math", graphnode.Opt{
		Inputs: []graphnode.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Body:     dropdown.New("Mode", []string{"Add", "Multiply"}, "Add", dropdown.Opt{}),
	})
	out := graphnode.New("Output", graphnode.Opt{
		Inputs:   []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{220, 40},
		Kind:     "output",
	})
	editor := nodeeditor.New(nodeeditor.Opt{
		Height: new(12.0),
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: math, In: 0},
			{From: math, Out: 0, To: out, In: 0},
		},
	}, value, math, out)
	a := app.New()
	window := a.NewWindowWith("Node editor", [2]int{760, 340}, app.Opts{}, column.New(column.Opt{Padding: 12}, editor))
	// #endregion node-editor
	example.Run(window)
}

func alternate() {
	// #region node-editor-alternate
	value := 1.0
	source := graphnode.New("Constant", graphnode.Opt{
		Outputs: []graphnode.Socket{
			{Name: "Value", Type: "float"},
		},
		Location: [2]float64{-180, 20},
		Kind:     "input",
		Width:    160,
	})
	result := graphnode.New("Result", graphnode.Opt{
		Inputs: []graphnode.Socket{
			{Name: "Input", Type: "float", Value: &value},
		},
		Location:  [2]float64{80, 20},
		Kind:      "output",
		Collapsed: true,
	})
	editor := nodeeditor.New(nodeeditor.Opt{Height: new(10.0)}, source, result)
	a := app.New()
	window := a.NewWindowWith(
		"Compact node editor", [2]int{680, 300},
		app.Opts{}, column.New(column.Opt{Padding: 16}, editor),
	)
	// #endregion node-editor-alternate
	example.Run(window)
}
