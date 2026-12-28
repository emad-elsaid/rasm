// SPDX-License-Identifier: GPL-3.0-or-later

// Command ramp demonstrates Ramp.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/ramp"
)

func main() {
	// #region ramp
	gradient := rasm.Init(&ramp.Ramp{})
	// #endregion ramp
	example.Show("ramp", 480, 300, gradient)
}
