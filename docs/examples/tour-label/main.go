// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-label displays a greeting with a single label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	// #region tour-label
	label := label.New("Hello, BUI", label.Opt{Bold: true})
	// #endregion tour-label
	example.Show("tour-label", 360, 90, label)
}
