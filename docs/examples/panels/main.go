// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region panels
	panel := ui.Panel("Panel", ui.PanelOpts{},
		ui.Label("Panel body", ui.LabelOpts{}),
	)
	tabs := ui.Tabs([]ui.Tab{
		{Title: "One", Page: ui.Column(ui.StackOpts{}, ui.Label("Page one", ui.LabelOpts{}))},
		{Title: "Two", Page: ui.Column(ui.StackOpts{}, ui.Label("Page two", ui.LabelOpts{}))},
	}, ui.TabsOpts{})
	rows := ui.Column(ui.StackOpts{})
	for _, text := range []string{"Row 1", "Row 2", "Row 3", "Row 4", "Row 5", "Row 6"} {
		rows.Add(ui.Label(text, ui.LabelOpts{}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Rows: ui.Ptr(2.0)})
	column := ui.Column(ui.StackOpts{}, panel, tabs, scroll)
	// #endregion panels
	example.Show("panels", 460, 360, column)
}
