// SPDX-License-Identifier: GPL-3.0-or-later

// Command graph-node defines graph nodes with typed sockets and controls.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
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

	// #region graph-node
	value := 0.5
	node := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{String: "Value"},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "input",
	})
	math := rasm.Init(&graphnode.GraphNode{
		Label:        text.Text{String: "Math"},
		Inputs:       []graphnode.Socket{{Name: "A", Type: "float", Value: &value}},
		Outputs:      []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location:     [2]float64{180, 0},
		InitialWidth: 210,
		Kind:         "converter",
		Content:      rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: []string{"Add", "Multiply"}, Initial: "Add"}),
	})
	// #endregion graph-node
	editor := rasm.Init(&nodeeditor.NodeEditor{HeightUnits: 10.0, Nodes: []*graphnode.GraphNode{node, math}})
	example.Show("graph-node", 480, 280, editor)
}

func alternate() {
	// #region graph-node-alternate
	amount := 0.25
	node := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Tint"},
		Inputs: []graphnode.Socket{
			{Name: "Amount", Type: "float", Value: &amount},
		},
		Outputs: []graphnode.Socket{
			{Name: "Color", Type: "color"},
		},
		Location:     [2]float64{0, 0},
		InitialWidth: 180,
		Kind:         "color",
		Collapsed:    true,
	})
	// #endregion graph-node-alternate
	editor := rasm.Init(&nodeeditor.NodeEditor{HeightUnits: 10.0, Nodes: []*graphnode.GraphNode{node}})
	example.Show("graph-node-alternate", 480, 280, editor)
}
