// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-label displays a greeting with a single label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-label
	label := uiwidgets.Label("Hello, BUI", uiwidgets.LabelOpts{Bold: true})
	// #endregion tour-label
	example.Show("tour-label", 360, 90, label)
}
