// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/emad-elsaid/rasm"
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
			return rasm.Init(&text.Text{String: fmt.Sprintf("Build %05d · %s", i+1, tasks[i%len(tasks)][0])})
		},
		FollowEnd: true,
	})

	return page("Activity · Sort by a column or select a task to append a log entry.",
		drow(section("Build tasks", "", results), section("Log", "", logs)),
		section("Virtual history", "Scroll through 10,000 entries.", history))
}

func previewPage() rasm.Widget {
	blue := rasm.Init(&radio.Radio{Label: text.Text{String: "Blue"}, Value: 1})
	amber := rasm.Init(&radio.Radio{Label: text.Text{String: "Amber"}})

	preview := rasm.Init(&text.Text{
		String: "Software preview",
		Align:  rasm.AlignCenter,
		Color:  &color.NRGBA{255, 255, 255, 255},
	})

	scene := rasm.Init(&viewport.Viewport{
		Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
			tint := color.NRGBA{46, 102, 171, 255}
			if amber.Value != 0 {
				tint = color.NRGBA{188, 115, 32, 255}
			}

			rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), tint)

			r.Min.X += rd.Pad()

			r.Max.X -= rd.Pad()
			rasm.Layout(preview, rd, rasm.Tight(float32(r.Dx()), float32(r.Dy()))).
				At(rd, float32(r.Min.X), float32(r.Min.Y))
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
	form := rasm.Init(&frame.Frame{String: "Background", Content: []rasm.Widget{options}})
	form.SetChildLayout(options, frame.Item{Manager: frame.GeomGrid, Sticky: rasm.AnchorW})

	return page(
		"Viewport · Change the color of the embedded preview.",
		rasm.Init(&markdown.Markdown{
			Source: "## Software fallback\n\nA **viewport** can draw a fallback when no external scene renderer is attached.",
		}),
		form,
		scene,
	)
}
