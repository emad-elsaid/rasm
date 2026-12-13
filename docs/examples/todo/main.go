// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo
	type todoTask struct {
		title       string
		description string
		done        bool
		view        *kit.Node
	}

	tasks := ui.Column()
	items := []*todoTask{}
	draftTitle, draftDescription := "", ""

	accent := ui.Color{0.42, 0.78, 0.62, 1}
	muted := ui.Color{0.58, 0.61, 0.66, 1}
	status := widgets.Label("", widgets.LabelOpts{Color: &accent, Bold: true})
	updateStatus := func() {
		done := 0
		for _, item := range items {
			if item.done {
				done++
			}
		}
		status.SetText(fmt.Sprintf("%d complete · %d tasks", done, len(items)))
	}

	var moveTask func(*todoTask, int)
	var removeTask func(*todoTask)
	var makeTaskView func(*todoTask) *kit.Node

	moveTask = func(item *todoTask, delta int) {
		for i, current := range items {
			if current != item {
				continue
			}
			next := i + delta
			if next < 0 || next >= len(items) || !tasks.Move(item.view, next) {
				return
			}
			items[i], items[next] = items[next], items[i]
			return
		}
	}
	removeTask = func(item *todoTask) {
		for i, current := range items {
			if current != item {
				continue
			}
			tasks.Remove(item.view)
			items = append(items[:i], items[i+1:]...)
			updateStatus()
			return
		}
	}
	makeTaskView = func(item *todoTask) *kit.Node {
		titleColor := &accent
		if item.done {
			titleColor = &muted
		}
		title := widgets.Label(item.title, widgets.LabelOpts{Color: titleColor, Bold: true})
		padding, spacing := 8, 6
		return ui.BoxWith(ui.StackOpts{
			Opts: ui.Opts{Fixed: true}, Padding: padding, Spacing: &spacing,
		}, ui.Row(
			widgets.Checkbox(" ", item.done, widgets.CheckOpts{
				Opts: ui.Opts{Fixed: true, Desc: "Mark task complete"},
				OnChange: func(value bool) {
					item.done = value
					if value {
						title.SetTextColorF(muted)
					} else {
						title.SetTextColorF(accent)
					}
					updateStatus()
				},
			}),
			ui.Column(
				title,
				widgets.Label(item.description, widgets.LabelOpts{Color: &muted}),
			),
			widgets.IconButton("TRIA_UP", widgets.IconButtonOpts{
				Opts:    ui.Opts{Fixed: true, Desc: "Move task up"},
				OnClick: func() { moveTask(item, -1) },
			}),
			widgets.IconButton("TRIA_DOWN", widgets.IconButtonOpts{
				Opts:    ui.Opts{Fixed: true, Desc: "Move task down"},
				OnClick: func() { moveTask(item, 1) },
			}),
			widgets.IconButton("X", widgets.IconButtonOpts{
				Opts:    ui.Opts{Fixed: true, Desc: "Delete task"},
				OnClick: func() { removeTask(item) },
			}),
		))
	}
	addTask := func(title, description string, done bool) {
		item := &todoTask{title: title, description: description, done: done}
		item.view = makeTaskView(item)
		items = append(items, item)
		tasks.Add(item.view)
		updateStatus()
	}

	titleInput := widgets.TextField("Title", "", widgets.TextOpts{
		Placeholder: "What needs doing?",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := widgets.TextArea("", widgets.TextAreaOpts{
		Rows: 2, OnChange: func(value string) { draftDescription = value },
	})
	addTask("Plan the week", "Choose the three things that matter most.", true)
	addTask("Send the project update", "Share progress and next steps with the team.", false)
	addTask("Take a proper break", "Step away from the screen for a few minutes.", false)

	padding, spacing := 12, 8
	app := ui.NewWith("Daybook", [2]int{520, 600}, ui.AppOpts{
		Padding: &padding,
		Spacing: &spacing,
	},
		ui.RowWith(ui.StackOpts{Opts: ui.Opts{Fixed: true}},
			ui.ColumnWith(ui.StackOpts{Opts: ui.Opts{Weight: 3}},
				widgets.Label("Daybook", widgets.LabelOpts{Bold: true}),
				widgets.Label("A calmer place for your next steps.", widgets.LabelOpts{Color: &muted}),
			),
			status,
		),
		ui.PanelWith("Add a task", ui.PanelOpts{Opts: ui.Opts{Fixed: true}},
			titleInput,
			widgets.Label("Description (optional)", widgets.LabelOpts{Color: &muted}),
			descriptionInput,
			widgets.Button("Add task", widgets.ButtonOpts{
				Opts: ui.Opts{Fixed: true},
				OnClick: func() {
					title := strings.TrimSpace(draftTitle)
					if title == "" {
						return
					}
					addTask(title, strings.TrimSpace(draftDescription), false)
					draftTitle, draftDescription = "", ""
					titleInput.SetTextValue("")
					descriptionInput.SetTextValue("")
				},
			}),
		),
		widgets.Label("My tasks", widgets.LabelOpts{Opts: ui.Opts{Fixed: true}}),
		ui.ScrollView(tasks, ui.ScrollOpts{Height: 200}),
	)
	// #endregion todo
	example.Run(app)
}
