// SPDX-License-Identifier: GPL-3.0-or-later

// Command graph-node defines graph nodes with typed sockets and controls.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region graph-node
	value := 0.5
	node := graphnode.New("Value", graphnode.Opt{
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "input",
	})
	math := graphnode.New("Math", graphnode.Opt{
		Inputs:   []nodeeditor.Socket{{Name: "A", Type: "float", Value: &value}},
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{180, 0},
		Kind:     "converter",
		Body:     dropdown.New("Mode", []string{"Add", "Multiply"}, "Add", dropdown.Opt{}),
	})
	// #endregion graph-node
	editor := nodeeditor.New(nodeeditor.Opt{Height: new(10.0)}, node, math)
	example.Show("graph-node", 480, 280, editor)
}

func alternate() {
	// #region graph-node-alternate
	amount := 0.25
	node := graphnode.New("Tint", graphnode.Opt{
		Inputs: []nodeeditor.Socket{
			{Name: "Amount", Type: "float", Value: &amount},
		},
		Outputs: []nodeeditor.Socket{
			{Name: "Color", Type: "color"},
		},
		Location:  [2]float64{0, 0},
		Width:     180,
		Kind:      "color",
		Collapsed: true,
	})
	// #endregion graph-node-alternate
	editor := nodeeditor.New(nodeeditor.Opt{Height: new(10.0)}, node)
	example.Show("graph-node-alternate", 480, 280, editor)
}
