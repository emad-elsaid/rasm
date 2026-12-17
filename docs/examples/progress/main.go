// SPDX-License-Identifier: GPL-3.0-or-later

// Command progress displays progress with an optional completion label.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region progress
	node := meter.NewProgress(0.68)
	// #endregion progress
	example.Show("progress", 440, 100, node)
}

func alternate() {
	// #region progress-alternate
	node := meter.NewProgress(
		1,
		meter.ProgressOpts{Text: "Complete"},
	)
	// #endregion progress-alternate
	example.Show("progress", 440, 100, node)
}
