// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-scroll
	rows := ui.Column(ui.StackOpts{})
	for _, text := range []string{
		"Row 1", "Row 2", "Row 3", "Row 4", "Row 5",
		"Row 6", "Row 7", "Row 8", "Row 9", "Row 10",
	} {
		rows.Add(ui.Label(text, ui.LabelOpts{}))
	}
	scroll := ui.ScrollView(rows, ui.ScrollOpts{Rows: ui.Ptr(4.0)})
	// #endregion tour-scroll
	example.Show("tour-scroll", 420, 240, scroll)
}
