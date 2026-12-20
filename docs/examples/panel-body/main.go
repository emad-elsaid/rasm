// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel-body demonstrates Panel Body.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/panelbody"
)

func main() {
	// #region panel-body
	body := panelbody.New(
		label.New("Output settings", label.Opt{}),
		checkbox.New("Transparent", false, checkbox.Opt{}),
	)
	// #endregion panel-body
	example.Show("panel-body", 480, 300, body)
}
