// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-editor builds a graph from value and math nodes.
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
	// #region tour-editor
	value := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{String: "Value"},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-180, 30},
		Kind:     "input",
	})
	node := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{String: "Math"},
		Inputs: []graphnode.Socket{
			{Name: "A", Type: "float"},
			{Name: "B", Type: "float"},
		},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{0, 0},
		Kind:     "converter",
		Content:  rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: []string{"Add", "Multiply"}, Initial: "Add"}),
	})
	editor := rasm.Init(&nodeeditor.NodeEditor{
		HeightUnits: 10.0,
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: node, In: 0},
		},
		Nodes: []*graphnode.GraphNode{value, node},
	})
	// #endregion tour-editor
	example.Show("tour-editor", 700, 320, editor)
}
