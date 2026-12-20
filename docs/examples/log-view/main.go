// SPDX-License-Identifier: GPL-3.0-or-later

// Command log-view filters build records as the query changes.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/logview"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
)

func main() {
	example.Show("log-view", 480, 300, buildLog())
}

func buildLog() *column.Column {
	// #region log-view
	logs := logview.New(logview.Opt{Rows: 6})
	logs.Append(
		"Build started",
		"Compiling widgets",
		"\x1b[32mPASS\x1b[0m  Layout tests",
		"\x1b[32mPASS\x1b[0m  Input tests",
		"Packaging assets",
		"\x1b[32mBuild complete\x1b[0m",
	)
	filter := search.New("", search.Opt{
		Placeholder: "Filter build log…",
		Live:        true,
		OnChange:    logs.SetFilter,
	})
	view := column.New(column.Opt{}, filter, logs)
	// #endregion log-view

	return view
}
