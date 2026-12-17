// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-label displays a greeting with a single label.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-label
	label := kit.NewLabel("Hello, BUI", kit.LabelOpts{Bold: true})
	// #endregion tour-label
	example.Show("tour-label", 360, 90, label)
}
