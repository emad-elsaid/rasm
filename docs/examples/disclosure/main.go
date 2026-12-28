// SPDX-License-Identifier: GPL-3.0-or-later

// Command disclosure demonstrates Disclosure.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region disclosure
	details := rasm.Init(&disclosure.Disclosure{
		Title:     "Build details",
		Collapsed: true,
		OnToggle:  func(open bool) { fmt.Println("Open:", open) },
		Content:   []rasm.Widget{rasm.Init(&text.Text{Text: "All checks passed"})},
	})
	// #endregion disclosure
	example.Show("disclosure", 480, 300, details)
}
