// SPDX-License-Identifier: GPL-3.0-or-later

// Command selectionmenu previews the touch controls above an editable field.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func main() {
	// #region selection-menu
	editor := rasm.Init(&textarea.Textarea{Text: "Press and hold a word to select it.", Rows: 3})
	preview := rasm.Init(&selectionmenu.SelectionMenu{Editor: editor})
	// #endregion selection-menu
	example.Show("selection-menu", 440, 260, preview, editor)
}
