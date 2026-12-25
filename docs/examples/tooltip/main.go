// SPDX-License-Identifier: GPL-3.0-or-later

// Command tooltip displays a tooltip.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	// #region tooltip
	node := tooltip.New("Save the current document\nCtrl+S")
	// #endregion tooltip
	example.Show("tooltip", 440, 120, node)
}
