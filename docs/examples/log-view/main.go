// SPDX-License-Identifier: GPL-3.0-or-later

// Command log-view filters build records as the query changes.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/search"
)

func main() {
	example.Show("log-view", 480, 300, buildLog())
}

func buildLog() *column.Column {
	// #region log-view
	logs := rasm.Init(&logview.LogView{Rows: 6})
	logs.Append(
		"Build started",
		"Compiling widgets",
		"\x1b[32mPASS\x1b[0m  Layout tests",
		"\x1b[32mPASS\x1b[0m  Input tests",
		"Packaging assets",
		"\x1b[32mBuild complete\x1b[0m",
	)

	filter := rasm.Init(&search.Search{Placeholder: "Filter build log…", OnChange: logs.SetFilter})
	view := rasm.Init(&column.Column{Content: []rasm.Widget{filter, logs}})
	// #endregion log-view

	return view
}
