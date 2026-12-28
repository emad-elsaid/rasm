// SPDX-License-Identifier: GPL-3.0-or-later

// Command diff-view demonstrates Diff View.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/diffview"
)

func main() {
	// #region diff-view
	patch := "--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-var n = 1\n+var n = 2\n"
	view := rasm.Init(&diffview.DiffView{Patch: patch, Mode: diffview.SideBySide, Rows: 8})
	// #endregion diff-view
	example.Show("diff-view", 480, 300, view)
}
