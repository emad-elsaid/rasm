// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-button pairs a greeting with a Save button.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-button
	label := rasm.Init(&text.Text{String: "Hello, Rasm", Bold: true})
	save := rasm.Init(&button.Button{String: "Save", Icon: icons.FileTick(), OnClick: func() {}})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, save)
}
