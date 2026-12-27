// SPDX-License-Identifier: GPL-3.0-or-later

// Command propertyinspector edits the dimensions of two objects together.
package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/propertyinspector"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
)

func main() {
	if example.Alternate() {
		animate()

		return
	}

	// #region propertyinspector
	fields := []propertyinspector.Field{
		{Name: "Width", Values: []float64{4, 8}},
		{Name: "Height", Values: []float64{3, 3}, Keyed: true},
	}
	areas := text.New("", text.Opt{})
	update := func(int) {
		w, h := fields[0].Values, fields[1].Values
		areas.SetText(fmt.Sprintf("Area A: %.2f     Area B: %.2f", w[0]*h[0], w[1]*h[1]))
	}
	inspector := rasm.Init(&propertyinspector.PropertyInspector{Fields: fields, OnChange: update})
	update(0)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{inspector, areas}})
	// #endregion propertyinspector
	example.Show("propertyinspector", 440, 180, root)
}

func animate() {
	// #region propertyinspector-alternate
	fields := []propertyinspector.Field{{Name: "Scale", Values: []float64{1}}}
	keys := map[int]float64{10: 1, 50: 2}
	frame := 10
	status := text.New("", text.Opt{})

	var inspector *propertyinspector.PropertyInspector

	seek := func(at float64) {
		frame = int(at)

		value, keyed := keys[frame]

		fields[0].Keyed = keyed

		if keyed {
			fields[0].Values[0] = value
		}

		inspector.Refresh()
		status.SetText(fmt.Sprintf("Frame %d · %d keys", frame, len(keys)))
	}
	sheet := rasm.Init(&timeline.Timeline{Step: 1, OnSeek: seek})
	sheet.SetView(0, 60)
	sheet.SetCursor(float64(frame))

	refresh := func() {
		events := make([]timeline.Event, 0, len(keys))
		for _, at := range slices.Sorted(maps.Keys(keys)) {
			events = append(events, timeline.Event{Start: float64(at)})
		}

		sheet.SetEvents(events)
		seek(float64(frame))
	}

	inspector = rasm.Init(&propertyinspector.PropertyInspector{
		Fields: fields,
		OnChange: func(int) {
			if fields[0].Keyed {
				keys[frame] = fields[0].Values[0]
			} else {
				delete(keys, frame)
			}

			refresh()
		},
	})

	refresh()
	// #endregion propertyinspector-alternate
	example.Show("propertyinspector", 480, 160, inspector, sheet, status)
}
