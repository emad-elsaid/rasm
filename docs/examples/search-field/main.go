// SPDX-License-Identifier: GPL-3.0-or-later

// Command search-field shows an object filter with a search icon and placeholder.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region search-field
	node := uiwidgets.SearchField("")
	// #endregion search-field
	example.Show("search-field", 440, 100, node)
}

func alternate() {
	// #region search-field-alternate
	node := uiwidgets.SearchField("mesh", uiwidgets.TextOpts{
		Placeholder: "Filter objects…",
		Icon:        "VIEWZOOM",
		Live:        true,
	})
	// #endregion search-field-alternate
	example.Show("search-field", 440, 100, node)
}
