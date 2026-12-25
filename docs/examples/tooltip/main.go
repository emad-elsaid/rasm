// SPDX-License-Identifier: GPL-3.0-or-later

// Command tooltip displays a tooltip.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	// #region tooltip
	node := button.New("Save", button.Opt{
		Tooltip: column.New(column.Opt{},
			label.New("Save document", label.Opt{Bold: true, Icon: icons.Info()}),
			label.New("Ctrl+S", label.Opt{Muted: true}),
		),
	})
	preview := tooltip.New(tooltip.Text("Save the current document\nCtrl+S"))
	// #endregion tooltip
	example.Show("tooltip", 440, 180, node, preview)
}
