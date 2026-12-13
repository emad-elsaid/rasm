// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-8
	type todoTask struct {
		title       string
		description string
		done        bool
		view        *kit.Node
	}

	draftTitle, draftDescription := "", ""
	tasks := ui.Column()
	items := []*todoTask{}
	titleInput := widgets.TextField("Task", "", widgets.TextOpts{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := widgets.TextArea("", widgets.TextAreaOpts{
		Rows: 2, OnChange: func(value string) { draftDescription = value },
	})
	moveTask := func(item *todoTask, delta int) {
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
	removeTask := func(item *todoTask) {
		for i, current := range items {
			if current == item {
				tasks.Remove(item.view)
				items = append(items[:i], items[i+1:]...)
				return
			}
		}
	}
	addTask := func(title, description string) {
		item := &todoTask{title: title, description: description}
		item.view = ui.Box(ui.Row(
			widgets.Checkbox("", item.done, widgets.CheckOpts{
				OnChange: func(value bool) { item.done = value },
			}),
			ui.Column(
				widgets.Label(item.title, widgets.LabelOpts{Bold: true}),
				widgets.Label(item.description),
			),
			widgets.Button("Up", widgets.ButtonOpts{
				OnClick: func() { moveTask(item, -1) },
			}),
			widgets.Button("Down", widgets.ButtonOpts{
				OnClick: func() { moveTask(item, 1) },
			}),
			widgets.Button("Delete", widgets.ButtonOpts{
				OnClick: func() { removeTask(item) },
			}),
		))
		items = append(items, item)
		tasks.Add(item.view)
	}
	app := ui.NewWith("To-do", [2]int{600, 480}, ui.AppOpts{},
		widgets.Label("My tasks"),
		ui.Row(
			titleInput,
			widgets.Button("Add", widgets.ButtonOpts{
				Opts: ui.Opts{Fixed: true},
				OnClick: func() {
					title := strings.TrimSpace(draftTitle)
					if title == "" {
						return
					}
					addTask(title, strings.TrimSpace(draftDescription))
					draftTitle, draftDescription = "", ""
					titleInput.SetTextValue("")
					descriptionInput.SetTextValue("")
				},
			}),
		),
		widgets.Label("Description (optional)"),
		descriptionInput,
		widgets.Label("Your tasks"),
		ui.ScrollView(tasks, ui.ScrollOpts{Height: 200}),
	)
	// #endregion todo-step-8
	example.Run(app)
}
