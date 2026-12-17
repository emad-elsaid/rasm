// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-editor builds a graph from value and math nodes.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
)

func main() {
	// #region tour-editor
	value := graphnode.New("Value", graphnode.Opt{
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-180, 30},
		Kind:     "input",
	})
	node := graphnode.New("Math", graphnode.Opt{
		Inputs: []nodeeditor.Socket{
			{Name: "A", Type: "float"},
			{Name: "B", Type: "float"},
		},
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Body:     dropdown.New("Mode", []string{"Add", "Multiply"}, "Add", dropdown.Opt{}),
	})
	editor := nodeeditor.New(nodeeditor.Opt{
		Height: new(10.0),
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: node, In: 0},
		},
	}, value, node)
	// #endregion tour-editor
	example.Show("tour-editor", 700, 320, editor)
}
