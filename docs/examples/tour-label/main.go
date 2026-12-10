// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-label
	label := ui.Label("Hello, BUI", ui.LabelOpts{Bold: true})
	// #endregion tour-label
	example.Show("tour-label", 360, 90, label)
}
