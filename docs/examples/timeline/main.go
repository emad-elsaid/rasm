// SPDX-License-Identifier: GPL-3.0-or-later

// Command timeline shows a request waterfall or an animation editor.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
)

func main() {
	if example.Alternate() {
		animation()

		return
	}

	// #region timeline
	blue := colors.RGBA([4]uint8{44, 103, 169, 255})
	green := colors.RGBA([4]uint8{27, 125, 107, 255})
	red := colors.RGBA([4]uint8{177, 65, 60, 255})
	requests := []timeline.Event{
		{Label: "GET /index.html", Duration: 165, BackgroundColor: blue},
		{Label: "GET /app.css", Track: 1, Start: 110, Duration: 145, BackgroundColor: green},
		{Label: "GET /app.js", Track: 2, Start: 110, Duration: 300, BackgroundColor: green},
		{Label: "GET /api/profile", Track: 3, Start: 240, Duration: 185, BackgroundColor: blue},
		{Label: "503  /api/feed", Track: 4, Start: 310, Duration: 260, BackgroundColor: red},
	}
	detail := rasm.Init(&text.Text{String: "Select a request to inspect its timing", Muted: true})
	chart := rasm.Init(&timeline.Timeline{
		Rows:   5,
		Format: func(ms float64) string { return fmt.Sprintf("%.0f ms", ms) },
		OnSelect: func(i int) {
			r := requests[i]
			detail.SetText(
				fmt.Sprintf("%s    ·    Start %.0f ms    ·    Duration %.0f ms", r.Label, r.Start, r.Duration),
			)
		},
	})
	chart.SetView(0, 600)
	chart.SetEvents(requests)
	// #endregion timeline
	example.Show("timeline", 633, 212, rasm.Init(&text.Text{String: "Network requests", Bold: true}), chart, detail)
}

func animation() {
	// #region timeline-alternate
	frame := rasm.Init(&text.Text{String: "Frame 48", Muted: true})
	track := rasm.Init(&timeline.Timeline{
		Rows:   4,
		Step:   1,
		Format: func(f float64) string { return fmt.Sprintf("%.0f f", f) },
		OnSeek: func(f float64) { frame.SetText(fmt.Sprintf("Frame %.0f", f)) },
	})
	track.SetView(0, 120)

	gold := colors.RGBA([4]uint8{255, 185, 63, 255})
	purple := colors.RGBA([4]uint8{103, 77, 163, 255})
	blue := colors.RGBA([4]uint8{46, 102, 171, 255})
	green := colors.RGBA([4]uint8{26, 123, 103, 255})
	track.SetEvents([]timeline.Event{
		{Start: 8, BackgroundColor: gold},
		{Start: 40, BackgroundColor: gold},
		{Start: 84, BackgroundColor: gold},
		{Start: 112, BackgroundColor: gold},
		{Track: 1, Start: 8, Duration: 32, Label: "Ease in", BackgroundColor: purple},
		{Track: 1, Start: 40, Duration: 44, Label: "Camera pan", BackgroundColor: blue},
		{Track: 1, Start: 84, Duration: 28, Label: "Ease out", BackgroundColor: purple},
		{Track: 2, Start: 8, Duration: 104, Label: "Audio", BackgroundColor: green},
		{Track: 3, Start: 40, Duration: 44, Child: rasm.Init(&button.Button{
			String: "Jump to pan",
			OnClick: func() {
				track.SetCursor(40)
				frame.SetText("Frame 40")
			},
		})},
	})
	track.SetCursor(48)
	// #endregion timeline-alternate
	example.Show("timeline", 633, 192, rasm.Init(&text.Text{String: "Camera animation", Bold: true}), track, frame)
}
