// SPDX-License-Identifier: GPL-3.0-or-later

// Command search-field shows an object filter with a search icon and placeholder.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region search-field
	node := search.New("", search.Opt{})
	// #endregion search-field
	example.Show("search-field", 440, 100, node)
}

func alternate() {
	// #region search-field-alternate
	node := search.New("mesh", search.Opt{
		Placeholder: "Filter objects…",
		Icon:        "VIEWZOOM",
		Live:        true,
	})
	// #endregion search-field-alternate
	example.Show("search-field", 440, 100, node)
}
