// SPDX-License-Identifier: GPL-3.0-or-later

// Command autocomplete demonstrates Autocomplete.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
)

func main() {
	// #region autocomplete
	prompt := rasm.Init(&autocomplete.Autocomplete{
		Suggestions: func(trigger rune, query string) []string {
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
