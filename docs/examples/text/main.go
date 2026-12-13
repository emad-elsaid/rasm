// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region text
	column := ui.Column(uiwidgets.TextField("Name", "Cube", uiwidgets.TextOpts{
		Placeholder: "Object name",
		Live:        true,
	}),
		uiwidgets.SearchField("wire", uiwidgets.TextOpts{}),
		uiwidgets.HotkeyField("Shortcut", "Ctrl S", uiwidgets.TextOpts{}),
		uiwidgets.TextArea("line one\nline two", uiwidgets.TextAreaOpts{Rows: 3}),
	)
	// #endregion text
	example.Show("text", 440, 340, column)
}
