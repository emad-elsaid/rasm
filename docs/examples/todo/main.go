// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo tracks task completion and supports reordering and deletion.
package main

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

// #region todo

type todoTask struct {
	title       string
	description string
	done        bool
	view        *kit.Node
}

type taskList struct {
	tasks  *kit.Node
	items  []*todoTask
	status *kit.Node
}

var (
	accent = ui.Color{0.42, 0.78, 0.62, 1}
	muted  = ui.Color{0.58, 0.61, 0.66, 1}
)

func (list *taskList) updateStatus() {
	done := 0
	for _, item := range list.items {
		if item.done {
			done++
		}
	}
	list.status.SetText(fmt.Sprintf("%d complete · %d tasks", done, len(list.items)))
}

func (list *taskList) moveTask(item *todoTask, delta int) {
	for i, current := range list.items {
		if current != item {
			continue
		}
		next := i + delta
		if next < 0 || next >= len(list.items) || !list.tasks.Move(item.view, next) {
			return
		}
		list.items[i], list.items[next] = list.items[next], list.items[i]

		return
	}
}

func (list *taskList) removeTask(item *todoTask) {
	for i, current := range list.items {
		if current != item {
			continue
		}
		list.tasks.Remove(item.view)
		list.items = append(list.items[:i], list.items[i+1:]...)
		list.updateStatus()

		return
	}
}

func (list *taskList) makeTaskView(item *todoTask) *kit.Node {
	titleColor := &accent
	if item.done {
		titleColor = &muted
	}
	title := widgets.Label(item.title, widgets.LabelOpts{Color: titleColor, Bold: true})
	padding, spacing := 8, 6

	return ui.BoxWith(ui.StackOpts{
		Fixed: true, Padding: padding, Spacing: &spacing,
	}, ui.Row(
		widgets.Checkbox(" ", item.done, widgets.CheckOpts{
			Fixed: true, Desc: "Mark task complete",
			OnChange: func(value bool) {
				item.done = value
				if value {
					title.SetTextColorF(muted)
				} else {
					title.SetTextColorF(accent)
				}
				list.updateStatus()
			},
		}),
		ui.Column(
			title,
			widgets.Label(item.description, widgets.LabelOpts{Color: &muted}),
		),
		widgets.IconButton("TRIA_UP", widgets.IconButtonOpts{
			Fixed: true, Desc: "Move task up",
			OnClick: func() { list.moveTask(item, -1) },
		}),
		widgets.IconButton("TRIA_DOWN", widgets.IconButtonOpts{
			Fixed: true, Desc: "Move task down",
			OnClick: func() { list.moveTask(item, 1) },
		}),
		widgets.IconButton("X", widgets.IconButtonOpts{
			Fixed: true, Desc: "Delete task",
			OnClick: func() { list.removeTask(item) },
		}),
	))
}

func (list *taskList) addTask(title, description string, done bool) {
	item := &todoTask{title: title, description: description, done: done}
	item.view = list.makeTaskView(item)
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
	list.updateStatus()
}

func (list *taskList) addPanel() *kit.Node {
	draftTitle, draftDescription := "", ""
	titleInput := widgets.TextField("Title", "", widgets.TextOpts{
		Placeholder: "What needs doing?",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := widgets.TextArea("", widgets.TextAreaOpts{
		Rows: 2, OnChange: func(value string) { draftDescription = value },
	})

	return ui.PanelWith("Add a task", ui.PanelOpts{Fixed: true},
		titleInput,
		widgets.Label("Description (optional)", widgets.LabelOpts{Color: &muted}),
		descriptionInput,
		widgets.Button("Add task", widgets.ButtonOpts{
			Fixed: true,
			OnClick: func() {
				title := strings.TrimSpace(draftTitle)
				if title == "" {
					return
				}
				list.addTask(title, strings.TrimSpace(draftDescription), false)
				draftTitle, draftDescription = "", ""
				titleInput.SetTextValue("")
				descriptionInput.SetTextValue("")
			},
		}),
	)
}

func buildApp() *ui.App {
	list := taskList{tasks: ui.Column()}

	list.status = widgets.Label("", widgets.LabelOpts{Color: &accent, Bold: true})

	panel := list.addPanel()
	list.addTask("Plan the week", "Choose the three things that matter most.", true)
	list.addTask("Send the project update", "Share progress and next steps with the team.", false)
	list.addTask("Take a proper break", "Step away from the screen for a few minutes.", false)

	padding, spacing := 12, 8

	return ui.NewAppWith("Daybook", [2]int{520, 600}, ui.AppOpts{
		Padding: &padding,
		Spacing: &spacing,
	},
		ui.RowWith(ui.StackOpts{Fixed: true},
			ui.ColumnWith(ui.StackOpts{Weight: 3},
				widgets.Label("Daybook", widgets.LabelOpts{Bold: true}),
				widgets.Label("A calmer place for your next steps.", widgets.LabelOpts{Color: &muted}),
			),
			list.status,
		),
		panel,
		widgets.Label("My tasks", widgets.LabelOpts{Fixed: true}),
		ui.ScrollView(list.tasks, ui.ScrollOpts{Height: 200}),
	)
}

// #endregion todo

func main() {
	example.Run(buildApp())
}
