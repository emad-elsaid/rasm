// SPDX-License-Identifier: GPL-3.0-or-later

// Command search-field shows an object filter with a search icon and placeholder.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region search-field
	node := rasm.Init(&search.Search{Placeholder: "Search"})
	// #endregion search-field
	example.Show("search-field", 440, 100, node)
}

func alternate() {
	// #region search-field-alternate
	results := text.New("", text.Opt{})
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

	field := rasm.Init(&search.Search{Text: "c", Placeholder: "Filter objects…", OnChange: filter})
	node := rasm.Init(&column.Column{Content: []rasm.Widget{field, results}})
	// #endregion search-field-alternate
	example.Show("search-field", 440, 160, node)
}
