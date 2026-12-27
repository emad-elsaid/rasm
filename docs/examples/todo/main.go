// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo tracks task completion and supports reordering and deletion.
package main

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// #region todo

type todoTask struct {
	title       string
	description string
	done        bool
	view        *box.Box
}

type taskList struct {
	tasks  *column.Column
	items  []*todoTask
	status *text.Text
	accent colors.Color
	muted  colors.Color
}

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

func (list *taskList) makeTaskView(item *todoTask) *box.Box {
	titleColor := &list.accent
	if item.done {
		titleColor = &list.muted
	}

	title := rasm.Init(&text.Text{Text: item.title, HasColorText: true, ColorText: titleColor.Bytes(), Bold: true})
	padding, spacing := 8, 6

	return rasm.Init(&box.Box{
		Padding: padding,
		Spacing: spacing,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{{}, flex.Portion(1), {}, {}, {}},
				Content: []rasm.Widget{
					rasm.Init(&checkbox.Checkbox{
						Label:   " ",
						Value:   checkbox.State(item.done),
						Tooltip: tooltip.Text("Mark task complete"),
						OnChange: func(value bool) {
							item.done = value
							if value {
								title.SetTextColorF(list.muted)
							} else {
								title.SetTextColorF(list.accent)
							}

							list.updateStatus()
						},
					}),
					rasm.Init(
						&column.Column{
							Content: []rasm.Widget{
								title,
								rasm.Init(
									&text.Text{
										Text:         item.description,
										HasColorText: true,
										ColorText:    list.muted.Bytes(),
									},
								),
							},
						},
					),
					button.New("", button.Opt{
						Icon: icons.TriaUp(), Flat: true,
						Tooltip: tooltip.Text("Move task up"),
						OnClick: func() { list.moveTask(item, -1) },
					}),
					button.New("", button.Opt{
						Icon: icons.TriaDown(), Flat: true,
						Tooltip: tooltip.Text("Move task down"),
						OnClick: func() { list.moveTask(item, 1) },
					}),
					button.New("", button.Opt{
						Icon: icons.X(), Flat: true,
						Tooltip: tooltip.Text("Delete task"),
						OnClick: func() { list.removeTask(item) },
					}),
				},
			}),
		},
	})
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
	titleInput := rasm.Init(&textfield.TextField{
		Label:       "Title",
		Placeholder: "What needs doing?",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := rasm.Init(
		&textarea.Textarea{Rows: 2, OnChange: func(value string) { draftDescription = value }},
	)

	return rasm.Init(&panel.Panel{
		Title: "Add a task",
		Content: []rasm.Widget{
			titleInput,
			rasm.Init(&text.Text{Text: "Description (optional)", HasColorText: true, ColorText: list.muted.Bytes()}),
			descriptionInput,
			button.New("Add task", button.Opt{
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
		},
	})
}

func buildWindow(a *app.App) *app.Window {
	list := taskList{
		tasks:  rasm.Init(&column.Column{}),
		accent: colors.Color{0.42, 0.78, 0.62, 1},
		muted:  colors.Color{0.58, 0.61, 0.66, 1},
	}

	list.status = rasm.Init(&text.Text{HasColorText: true, ColorText: list.accent.Bytes(), Bold: true})

	controls := list.addPanel()
	list.addTask("Plan the week", "Choose the three things that matter most.", true)
	list.addTask("Send the project update", "Share progress and next steps with the team.", false)
	list.addTask("Take a proper break", "Step away from the screen for a few minutes.", false)

	padding, spacing := 12, 8

	root := rasm.Init(&column.Column{
		Padding: padding,
		Spacing: spacing,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(3)},
				Content: []rasm.Widget{
					rasm.Init(&column.Column{
						Content: []rasm.Widget{
							rasm.Init(&text.Text{Text: "Daybook", Bold: true}),
							rasm.Init(&text.Text{
								Text:         "A calmer place for your next steps.",
								HasColorText: true,
								ColorText:    list.muted.Bytes(),
							}),
						},
					}),
					list.status,
				},
			}),
			controls,
			rasm.Init(&text.Text{Text: "My tasks"}),
			rasm.Init(&scroll.Scroll{Content: list.tasks, Height: 200}),
		},
	})

	return a.NewWindowWith("Daybook", [2]int{520, 600}, app.Opts{}, root)
}

// #endregion todo

func main() {
	example.Run(buildWindow(app.New()))
}
