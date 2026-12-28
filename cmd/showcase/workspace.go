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
	logs := logview.New(logview.Opt{Rows: 4})
	logs.Append("Select a task to inspect its result.")

	tasks := [][2]string{{"Compile", "Passed"}, {"Render", "Passed"}, {"Publish", "Pending"}}
	results := table.New([]table.Column[[2]string]{
		{Title: "Task", Text: func(task [2]string) string { return task[0] }},
		{Title: "Status", Text: func(task [2]string) string { return task[1] }},
	}, tasks, table.Opt{Rows: 3, OnChange: func(i int) {
		if i >= 0 {
			logs.Append(strings.Join(tasks[i][:], ": "))
		}
	}})
	history := virtuallist.New(10000, func(i int) rasm.Widget {
		return text.New(fmt.Sprintf("Build %05d · %s", i+1, tasks[i%len(tasks)][0]), text.Opt{})
	}, virtuallist.Opt{Height: 180, FollowEnd: true})

	return page("Activity · Sort by a column or select a task to append a log entry.",
		drow(section("Build tasks", "", results), section("Log", "", logs)),
		section("Virtual history", "Scroll through 10,000 entries.", history))
}

func previewPage() rasm.Widget {
	blue, amber := radio.New(), radio.New()
	blue.SetLabel("Blue")
	amber.SetLabel("Amber")
	blue.SetValueSilent(1)

	preview := text.New("Software preview", text.Opt{
		Align: rasm.AlignCenter,
		Color: &colors.Color{1, 1, 1, 1},
	})

	scene := viewport.New(viewport.Opt{Fallback: func(rd *rasm.Renderer, r image.Rectangle, _ error) {
		tint := [4]uint8{46, 102, 171, 255}
		if amber.Value != 0 {
			tint = [4]uint8{188, 115, 32, 255}
		}

		rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), tint)

		r.Min.X += rd.Pad()

		r.Max.X -= rd.Pad()
		rasm.Arrange(preview, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)
		rasm.DrawTree(preview, rd)
	}})

	for option, peer := range map[*radio.Radio]*radio.Radio{blue: amber, amber: blue} {
		option.NoUndo = true
		rasm.On(option, rasm.Handlers{Change: func(rasm.Widget) {
			peer.SetValueSilent(0)
			scene.InvalidateContent()
			scene.Invalidate()
		}})
	}

	options := fixedRow(blue, amber)
	form := frame.New(options)
	form.SetChildLayout(options, frame.Item{Manager: frame.GeomGrid, Sticky: rasm.AnchorW})
	form.SetText("Background")

	return page(
		"Viewport · Change the color of the embedded preview.",
		markdown.New(
			"## Software fallback\n\nA **viewport** can draw a fallback when no external scene renderer is attached.",
			markdown.Opt{},
		),
		form,
		scene,
	)
}
