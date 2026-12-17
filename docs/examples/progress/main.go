// SPDX-License-Identifier: GPL-3.0-or-later

// Command progress displays progress with an optional completion label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region progress
	node := uiwidgets.Progress(0.68)
	// #endregion progress
	example.Show("progress", 440, 100, node)
}

func alternate() {
	// #region progress-alternate
	node := uiwidgets.Progress(
		1,
		uiwidgets.ProgressOpts{Text: "Complete"},
	)
	// #endregion progress-alternate
	example.Show("progress", 440, 100, node)
}
