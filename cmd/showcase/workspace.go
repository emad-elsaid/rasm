// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/diffview"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

func (d *demo) workspacePage() rasm.Widget {
	return sidetabs.New([]sidetabs.SideTab{
		{Title: "Code review", Icon: icons.Text(), Page: d.reviewPage()},
		{Title: "Activity", Icon: icons.Console(), Page: activityPage()},
		{Title: "Viewport", Icon: icons.ShadingRendered(), Page: previewPage()},
	}, sidetabs.Opt{Fill: true})
}

func (d *demo) reviewPage() rasm.Widget {
	const source = "package main\n\nfunc main() {\n    println(42)\n}"

	preview := codeview.New(source, codeview.Opt{Language: "go", LineNumbers: true, MaxLines: 8})
	editor := codeeditor.New(source, codeeditor.Opt{Rows: 8, OnChange: preview.SetSource})

	const patch = "--- a/main.go\n+++ b/main.go\n@@ -4 +4 @@\n-    println(41)\n+    println(42)\n"

	diff := diffview.New(patch, diffview.Opt{Mode: diffview.SideBySide, Rows: 4})
	status := richtext.New([]richtext.Run{
		{Text: "Review draft  ", Bold: true}, {Text: "Restore original source", Link: "reset"},
	}, richtext.Opt{OnLink: func(string) {
		editor.SetTextValue(source)
		preview.SetSource(source)
		d.flash("Source restored")
	}})
	comment := autocomplete.New("", autocomplete.Opt{
		Rows: 3,
		Suggest: func(trigger rune, query string) []string {
			if trigger != '@' {
				return nil
			}

			var matches []string

			for _, name := range []string{"design", "graphics", "reviewers"} {
				if strings.HasPrefix(name, query) {
					matches = append(matches, name)
				}
			}

			return matches
		},
	})

	return page("Code review · Use the icons on the left for activity and viewport examples.",
		status, drow(section("Go editor", "", editor), section("Live preview", "", preview)),
		disclosure.New("Original patch", disclosure.Opt{}, diff),
		section("Comment", "Type @ to mention a team.", comment))
}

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
		return label.New(fmt.Sprintf("Build %05d · %s", i+1, tasks[i%len(tasks)][0]), label.Opt{})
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

	scene := viewport.New(viewport.Opt{Fallback: func(rd *rasm.Renderer, r rasm.Rect, _ error) {
		tint := [4]uint8{46, 102, 171, 255}
		if amber.Value != 0 {
			tint = [4]uint8{188, 115, 32, 255}
		}

		rd.Fill(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), tint)
		rd.TextIn(r, "Software preview", [4]uint8{255, 255, 255, 255}, rasm.AlignCenter, false)
	}})

	for option, peer := range map[*radio.Radio]*radio.Radio{blue: amber, amber: blue} {
		option.NoUndo = true
		rasm.On(option, rasm.Handlers{Change: func(rasm.Widget) {
			peer.SetValueSilent(0)
			scene.Redraw()
		}})
	}

	options := fixedRow(blue, amber)
	options.BaseWidget().SetGeometry(rasm.Geom{Manager: rasm.GeomGrid, Sticky: rasm.AnchorW})

	form := frame.New(options)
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
