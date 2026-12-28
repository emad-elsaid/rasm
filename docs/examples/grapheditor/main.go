// SPDX-License-Identifier: GPL-3.0-or-later

// Command grapheditor demonstrates keyframe and path editing.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		path()

		return
	}

	// #region grapheditor
	readout := rasm.Init(&text.Text{String: "Drag a square key or a round tangent", Muted: true})
	graph := rasm.Init(&grapheditor.GraphEditor{
		Snap: grapheditor.Point{Time: 1, Value: 0.05},
		OnChange: func(i int, k grapheditor.Keyframe) {
			readout.SetText(
				fmt.Sprintf(
					"Key %d    Frame %.0f    Opacity %.2f    Handle offsets: Δy %.2f / %.2f",
					i+1,
					k.Time,
					k.Value,
					k.In.Value,
					k.Out.Value,
				),
			)
		},
	})
	graph.SetView(grapheditor.Point{Value: -0.25}, grapheditor.Point{Time: 100, Value: 1.25})
	graph.SetKeys([]grapheditor.Keyframe{
		{Time: 5, Out: grapheditor.Point{Time: 16}},
		{Time: 40, Value: 1, In: grapheditor.Point{Time: -10}, Out: grapheditor.Point{Time: 14}},
		{Time: 95, Value: 0.3, In: grapheditor.Point{Time: -16, Value: 0.5}},
	})
	// #endregion grapheditor
	example.Show("grapheditor", 633, 300, rasm.Init(&text.Text{String: "Opacity by frame", Bold: true}), graph, readout)
}

func path() {
	// #region grapheditor-alternate
	path := rasm.Init(&grapheditor.GraphEditor{Path: true})
	path.SetView(grapheditor.Point{}, grapheditor.Point{Time: 10, Value: 4})
	path.SetKeys([]grapheditor.Keyframe{
		{Time: 1, Value: 1, Out: grapheditor.Point{Time: 3, Value: 2}},
		{Time: 8, Value: 2, In: grapheditor.Point{Time: -1, Value: -2}, Out: grapheditor.Point{Time: 1, Value: 2}},
		{Time: 4, Value: 3, In: grapheditor.Point{Time: 2, Value: 1}},
	})
	// #endregion grapheditor-alternate
	example.Show("grapheditor", 633, 300, rasm.Init(&text.Text{String: "Motion path", Bold: true}), path,
		rasm.Init(&text.Text{String: "Drag empty space to pan. Scroll to zoom.", Muted: true}))
}
