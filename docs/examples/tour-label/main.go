// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-label displays a greeting with a single label.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-label
	label := text.New("Hello, Rasm", text.Opt{Bold: true})
	// #endregion tour-label
	example.Show("tour-label", 360, 90, label)
}
