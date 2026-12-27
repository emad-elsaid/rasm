// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-scroll constrains ten rows to a scrolling view.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-scroll
	rows := column.New(column.Opt{})
	for _, name := range []string{
		"Row 1", "Row 2", "Row 3", "Row 4", "Row 5",
		"Row 6", "Row 7", "Row 8", "Row 9", "Row 10",
	} {
		rows.Add(text.New(name, text.Opt{}))
	}

	scroller := scroll.New(rows, scroll.Opt{Rows: new(4.0)})
	// #endregion tour-scroll
	example.Show("tour-scroll", 420, 240, scroller)
}
