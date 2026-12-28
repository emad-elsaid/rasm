// SPDX-License-Identifier: GPL-3.0-or-later

// Command selectionhandles previews the touch controls above an editable field.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func main() {
	// #region selection-handles
	editor := rasm.Init(&textarea.Textarea{Text: "Press and hold a word to select it.", Rows: 3})
	sample := rasm.Init(&textarea.Textarea{Text: "Select"})
	sample.Ime().SetCaret(240, 80, 1, 20)
	sample.Ime().SetAnchor(rasm.Pixels(160, 80, 1, 20))

	preview := rasm.Init(&selectionhandles.SelectionHandles{Owner: sample})
	preview.SetGeometry(rasm.Geom{Reqh: 130})
	// #endregion selection-handles
	example.Show("selection-handles", 440, 260, preview, editor)
}
