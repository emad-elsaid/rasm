// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-scroll constrains ten rows to a scrolling view.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-scroll
	rows := kit.NewColumn()
	for _, text := range []string{
		"Row 1", "Row 2", "Row 3", "Row 4", "Row 5",
		"Row 6", "Row 7", "Row 8", "Row 9", "Row 10",
	} {
		rows.Add(kit.NewLabel(text, kit.LabelOpts{}))
	}
	scroll := kit.NewScrollView(rows, kit.ScrollOpts{Rows: new(4.0)})
	// #endregion tour-scroll
	example.Show("tour-scroll", 420, 240, scroll)
}
