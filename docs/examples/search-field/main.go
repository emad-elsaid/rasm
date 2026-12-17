// SPDX-License-Identifier: GPL-3.0-or-later

// Command search-field shows an object filter with a search icon and placeholder.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region search-field
	node := text.NewSearchField("")
	// #endregion search-field
	example.Show("search-field", 440, 100, node)
}

func alternate() {
	// #region search-field-alternate
	node := text.NewSearchField("mesh", text.TextOpts{
		Placeholder: "Filter objects…",
		Icon:        "VIEWZOOM",
		Live:        true,
	})
	// #endregion search-field-alternate
	example.Show("search-field", 440, 100, node)
}
