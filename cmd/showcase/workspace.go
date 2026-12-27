// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"image"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

func activityPage() rasm.Widget {
	logs := rasm.Init(&logview.LogView{Rows: 4})
	logs.Append("Select a task to inspect its result.")

	tasks := [][2]string{{"Compile", "Passed"}, {"Render", "Passed"}, {"Publish", "Pending"}}
	results := rasm.Init(&table.Table[[2]string]{
		Columns: []table.Column[[2]string]{
			{Title: "Task", Text: func(task [2]string) string { return task[0] }},
			{Title: "Status", Text: func(task [2]string) string { return task[1] }},
		},
		Data: tasks,
		Rows: 3,
		OnChange: func(i int) {
			if i >= 0 {
				logs.Append(strings.Join(tasks[i][:], ": "))
			}
		},
	})
	history := rasm.Init(&virtuallist.VirtualList{
		Count: 10000,
		Build: func(i int) rasm.Widget {
			return rasm.Init(&text.Text{Text: fmt.Sprintf("Build %05d · %s", i+1, tasks[i%len(tasks)][0])})
		},
		Height:    180,
		FollowEnd: true,
	})

	return page("Activity · Sort by a column or select a task to append a log entry.",
		drow(section("Build tasks", "", results), section("Log", "", logs)),
		section("Virtual history", "Scroll through 10,000 entries.", history))
}

func previewPage() rasm.Widget {
	blue, amber := rasm.Init(&radio.Radio{}), rasm.Init(&radio.Radio{})
	blue.SetLabel("Blue")
	amber.SetLabel("Amber")
	blue.SetValueSilent(1)

	preview := rasm.Init(&text.Text{
		Text:         "Software preview",
		Align:        rasm.AlignCenter,
		HasColorText: true,
		ColorText:    (colors.Color{1, 1, 1, 1}).Bytes(),
	})

	scene := rasm.Init(&viewport.Viewport{
		Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
			tint := [4]uint8{46, 102, 171, 255}
			if amber.Value != 0 {
				tint = [4]uint8{188, 115, 32, 255}
			}

			rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), tint)

			r.Min.X += rd.Pad()

			r.Max.X -= rd.Pad()
			rasm.Arrange(preview, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)
			rasm.DrawTree(preview, rd)
		},
	})

	for option, peer := range map[*radio.Radio]*radio.Radio{blue: amber, amber: blue} {
		option.NoUndo = true
		rasm.On(option, rasm.Handlers{Change: func(rasm.Widget) {
			peer.SetValueSilent(0)
			scene.InvalidateContent()
			scene.Invalidate()
		}})
	}

	options := fixedRow(blue, amber)
	form := rasm.Init(&frame.Frame{Content: []rasm.Widget{options}})
	form.SetChildLayout(options, frame.Item{Manager: frame.GeomGrid, Sticky: rasm.AnchorW})
	form.SetText("Background")

	return page(
		"Viewport · Change the color of the embedded preview.",
		rasm.Init(&markdown.Markdown{
			Source: "## Software fallback\n\nA **viewport** can draw a fallback when no external scene renderer is attached.",
		}),
		form,
		scene,
	)
}
