// SPDX-License-Identifier: GPL-3.0-or-later

// Command curve demonstrates Curve.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/curve"
)

func main() {
	// #region curve
	editor := rasm.Init(&curve.Curve{})
	editor.SetChannelCount(3)
	editor.SetChannel(1)
	// #endregion curve
	example.Show("curve", 480, 300, editor)
}
