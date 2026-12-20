// SPDX-License-Identifier: GPL-3.0-or-later

// Command ramp demonstrates Ramp.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/ramp"
)

func main() {
	// #region ramp
	gradient := ramp.New()
	// #endregion ramp
	example.Show("ramp", 480, 300, gradient)
}
