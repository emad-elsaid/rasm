// SPDX-License-Identifier: GPL-3.0-or-later

// Command dope-sheet groups editable keyframes by channel.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
)

func main() {
	// #region dope-sheet
	state := rasm.Init(&text.Text{String: "Drag keys or Shift-drag a frame range"})
	sheet := rasm.Init(&timeline.Timeline{
		Rows:     3,
		Step:     1,
		Editable: true,
		Tracks:   []timeline.Track{{Label: "Position"}, {Label: "Rotation"}, {Label: "Scale"}},
		Format:   func(f float64) string { return fmt.Sprintf("%.0f f", f) },
		OnRange:  func(a, b float64) { state.SetText(fmt.Sprintf("Range %.0f – %.0f", a, b)) },
		OnEdit:   func(keys []timeline.Event) { state.SetText(fmt.Sprintf("Updated %d keys", len(keys))) },
		OnSeek:   func(f float64) { state.SetText(fmt.Sprintf("Frame %.0f", f)) },
	})
	sheet.SetView(0, 120)

	var keys []timeline.Event

	for channel, frames := range [][]float64{{5, 30, 70, 105}, {5, 45, 70}, {30, 45, 105}} {
		for _, f := range frames {
			keys = append(
				keys,
				timeline.Event{Start: f, Track: channel, BackgroundColor: colors.RGBA([4]uint8{238, 171, 58, 255})},
			)
		}
	}

	sheet.SetEvents(keys)
	sheet.SetCursor(45)
	// #endregion dope-sheet
	example.Show("dope-sheet", 600, 154, sheet, state)
}
