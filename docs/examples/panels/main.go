// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region panels
	panel := ui.Panel("Panel", uiwidgets.Label("Panel body", uiwidgets.LabelOpts{}))
	tabs := ui.Tabs([]ui.Tab{
		{Title: "One", Page: ui.Column(uiwidgets.Label("Page one", uiwidgets.LabelOpts{}))},
		{Title: "Two", Page: ui.Column(uiwidgets.Label("Page two", uiwidgets.LabelOpts{}))},
	})
	rows := ui.Column()
	for _, text := range []string{"Row 1", "Row 2", "Row 3", "Row 4", "Row 5", "Row 6"} {
		rows.Add(uiwidgets.Label(text, uiwidgets.LabelOpts{}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Rows: new(2.0)})
	column := ui.Column(panel, tabs, scroll)
	// #endregion panels
	example.Show("panels", 460, 360, column)
}
