// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region text
	column := ui.Column(ui.StackOpts{},
		ui.TextField("Name", "Cube", ui.TextOpts{
			Placeholder: "Object name",
			Live:        true,
		}),
		ui.SearchField("wire", ui.TextOpts{}),
		ui.HotkeyField("Shortcut", "Ctrl S", ui.TextOpts{}),
		ui.TextArea("line one\nline two", ui.TextAreaOpts{Rows: 3}),
	)
	// #endregion text
	example.Show("text", 440, 340, column)
}
