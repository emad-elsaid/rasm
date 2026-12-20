// SPDX-License-Identifier: GPL-3.0-or-later

// Command disclosure demonstrates Disclosure.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region disclosure
	details := disclosure.New("Build details", disclosure.Opt{
		Collapsed: true,
		OnToggle:  func(open bool) { fmt.Println("Open:", open) },
	}, label.New("All checks passed", label.Opt{}))
	// #endregion disclosure
	example.Show("disclosure", 480, 300, details)
}
