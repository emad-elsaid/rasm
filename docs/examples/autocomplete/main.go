// SPDX-License-Identifier: GPL-3.0-or-later

// Command autocomplete demonstrates Autocomplete.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/autocomplete"
)

func main() {
	// #region autocomplete
	prompt := autocomplete.New("", autocomplete.Opt{
		Suggest: func(trigger rune, query string) []string {
			if trigger != '/' {
				return nil
			}
			var matches []string

			for _, command := range []string{"help", "history", "clear"} {
				if strings.HasPrefix(command, query) {
					matches = append(matches, command)
				}
			}

			return matches
		},
	})
	// #endregion autocomplete
	example.Show("autocomplete", 480, 300, prompt)
}
