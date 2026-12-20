// SPDX-License-Identifier: GPL-3.0-or-later

// Command diff-view demonstrates Diff View.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/diffview"
)

func main() {
	// #region diff-view
	patch := "--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-var n = 1\n+var n = 2\n"
	view := diffview.New(patch, diffview.Opt{Mode: diffview.SideBySide, Rows: 8})
	// #endregion diff-view
	example.Show("diff-view", 480, 300, view)
}
