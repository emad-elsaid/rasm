// SPDX-License-Identifier: GPL-3.0-or-later

// Command toast displays confirmation after each save.
package main

import (
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toast"
)

func main() {
	// #region toast
	node := rasm.Init(
		&toast.Toast{Message: text.Text{Text: "Project saved", Icon: icons.Checkmark()}, Duration: 4 * time.Second},
	)
	save := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Save project"},
		OnClick: func() {
			node.Show("Project saved")
		},
	})
	// #endregion toast
	example.Show("toast", 440, 130, save, node)
}
