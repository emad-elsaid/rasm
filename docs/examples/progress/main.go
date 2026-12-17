// SPDX-License-Identifier: GPL-3.0-or-later

// Command progress displays progress with an optional completion label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region progress
	node := progress.New(0.68, progress.Opt{})
	// #endregion progress
	example.Show("progress", 440, 100, node)
}

func alternate() {
	// #region progress-alternate
	node := progress.New(
		1,
		progress.Opt{Text: "Complete"},
	)
	// #endregion progress-alternate
	example.Show("progress", 440, 100, node)
}
