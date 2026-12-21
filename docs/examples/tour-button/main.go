// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-button pairs a greeting with a Save button.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region tour-button
	label := label.New("Hello, Rasm", label.Opt{Bold: true})
	button := button.New("Save", button.Opt{
		Icon:    icons.FileTick(),
		OnClick: func() {},
	})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, button)
}
