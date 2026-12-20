// SPDX-License-Identifier: GPL-3.0-or-later

// Command search-field shows an object filter with a search icon and placeholder.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region search-field
	node := search.New("", search.Opt{Placeholder: "Search"})
	// #endregion search-field
	example.Show("search-field", 440, 100, node)
}

func alternate() {
	// #region search-field-alternate
	results := label.New("", label.Opt{})
	filter := func(query string) {
		var matches []string

		for _, name := range []string{"Cube", "Camera", "Light", "Sphere"} {
			if strings.Contains(strings.ToLower(name), strings.ToLower(query)) {
				matches = append(matches, name)
			}
		}
		if len(matches) == 0 {
			results.SetText("No matches")

			return
		}
		results.SetText(strings.Join(matches, " · "))
	}
	filter("c")
	field := search.New("c", search.Opt{
		Placeholder: "Filter objects…",
		Live:        true,
		OnChange:    filter,
	})
	node := column.New(column.Opt{}, field, results)
	// #endregion search-field-alternate
	example.Show("search-field", 440, 160, node)
}
