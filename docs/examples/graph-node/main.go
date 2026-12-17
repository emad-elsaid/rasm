// SPDX-License-Identifier: GPL-3.0-or-later

// Command graph-node defines graph nodes with typed sockets and controls.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region graph-node
	value := 0.5
	node := uinodes.GraphNode("Value", uinodes.GraphNodeOpts{
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "input",
	})
	math := uinodes.GraphNode("Math", uinodes.GraphNodeOpts{
		Inputs:   []uinodes.Socket{{Name: "A", Type: "float", Value: &value}},
		Outputs:  []uinodes.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{180, 0},
		Kind:     "converter",
		Controls: []uinodes.Control{
			{
				Kind: "dropdown", Label: "Mode",
				Options: []string{"Add", "Multiply"},
			},
		},
	})
	// #endregion graph-node
	example.Show("graph-node", 480, 280, node, math)
}

func alternate() {
	// #region graph-node-alternate
	amount := 0.25
	node := uinodes.GraphNode("Tint", uinodes.GraphNodeOpts{
		Inputs: []uinodes.Socket{
			{Name: "Amount", Type: "float", Value: &amount},
		},
		Outputs: []uinodes.Socket{
			{Name: "Color", Type: "color"},
		},
		Location:  [2]float64{0, 0},
		Width:     180,
		Kind:      "color",
		Collapsed: true,
	})
	// #endregion graph-node-alternate
	example.Show("graph-node-alternate", 480, 280, node)
}
