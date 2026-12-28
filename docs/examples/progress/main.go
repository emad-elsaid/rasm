// SPDX-License-Identifier: GPL-3.0-or-later

// Command progress displays progress with an optional completion label.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region progress
	node := &progress.Progress{Factor: 0.68}
	// #endregion progress
	example.Show("progress", 440, 100, node)
}

func alternate() {
	// #region progress-alternate
	node := &progress.Progress{Factor: 1, Caption: text.Text{Text: "Complete"}}
	// #endregion progress-alternate
	example.Show("progress", 440, 100, node)
}
