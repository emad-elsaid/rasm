// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo tracks task completion and supports reordering and deletion.
package main

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

// #region todo

type todoTask struct {
	title       string
	description string
	done        bool
	view        *kit.Box
}

type taskList struct {
	tasks  *kit.Column
	items  []*todoTask
	status *kit.Label
}

var (
	accent = kit.Color{0.42, 0.78, 0.62, 1}
	muted  = kit.Color{0.58, 0.61, 0.66, 1}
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

func (list *taskList) makeTaskView(item *todoTask) *kit.Box {
	titleColor := &accent
	if item.done {
		titleColor = &muted
	}
	title := kit.NewLabel(item.title, kit.LabelOpts{Color: titleColor, Bold: true})
	padding, spacing := 8, 6

	return kit.NewBoxWith(kit.StackOpts{
		Fixed: true, Padding: padding, Spacing: &spacing,
	}, kit.NewRow(
		controls.NewCheckbox(" ", item.done, controls.CheckOpts{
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
		kit.NewColumn(
			title,
			kit.NewLabel(item.description, kit.LabelOpts{Color: &muted}),
		),
		controls.NewIconButton("TRIA_UP", controls.IconButtonOpts{
			Fixed: true, Desc: "Move task up",
			OnClick: func() { list.moveTask(item, -1) },
		}),
		controls.NewIconButton("TRIA_DOWN", controls.IconButtonOpts{
			Fixed: true, Desc: "Move task down",
			OnClick: func() { list.moveTask(item, 1) },
		}),
		controls.NewIconButton("X", controls.IconButtonOpts{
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

func (list *taskList) addPanel() *panel.Panel {
	draftTitle, draftDescription := "", ""
	titleInput := text.NewTextField("Title", "", text.TextOpts{
		Placeholder: "What needs doing?",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := text.NewTextArea("", text.TextAreaOpts{
		Rows: 2, OnChange: func(value string) { draftDescription = value },
	})

	return panel.NewPanelWith("Add a task", panel.PanelOpts{Fixed: true},
		titleInput,
		kit.NewLabel("Description (optional)", kit.LabelOpts{Color: &muted}),
		descriptionInput,
		controls.NewButton("Add task", controls.ButtonOpts{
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

func buildApp() *app.App {
	list := taskList{tasks: kit.NewColumn()}

	list.status = kit.NewLabel("", kit.LabelOpts{Color: &accent, Bold: true})

	panel := list.addPanel()
	list.addTask("Plan the week", "Choose the three things that matter most.", true)
	list.addTask("Send the project update", "Share progress and next steps with the team.", false)
	list.addTask("Take a proper break", "Step away from the screen for a few minutes.", false)

	padding, spacing := 12, 8

	return app.NewAppWith("Daybook", [2]int{520, 600}, app.AppOpts{
		Padding: &padding,
		Spacing: &spacing,
	},
		kit.NewRowWith(kit.StackOpts{Fixed: true},
			kit.NewColumnWith(kit.StackOpts{Weight: 3},
				kit.NewLabel("Daybook", kit.LabelOpts{Bold: true}),
				kit.NewLabel("A calmer place for your next steps.", kit.LabelOpts{Color: &muted}),
			),
			list.status,
		),
		panel,
		kit.NewLabel("My tasks", kit.LabelOpts{Fixed: true}),
		kit.NewScrollView(list.tasks, kit.ScrollOpts{Height: 200}),
	)
}

// #endregion todo

func main() {
	example.Run(buildApp())
}
