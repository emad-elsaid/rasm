// SPDX-License-Identifier: GPL-3.0-or-later

// Command rich-text demonstrates Rich Text.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/richtext"
)

func main() {
	// #region rich-text
	status := rasm.Init(&richtext.Richtext{
		Runs: []richtext.Run{
			{Text: "Build passed. ", Bold: true},
			{Text: "View log", Link: "/build/42"},
		},
		OnLink: func(target string) { fmt.Println(target) },
	})

	// #endregion rich-text
	example.Show("rich-text", 480, 300, status)
}
