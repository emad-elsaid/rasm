// SPDX-License-Identifier: GPL-3.0-or-later

// Command toast displays confirmation after each save.
package main

import (
	"time"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/toast"
)

func main() {
	// #region toast
	node := toast.New("Project saved", toast.Opt{
		Icon: "CHECKMARK", Duration: 4 * time.Second,
	})
	save := button.New("Save project", button.Opt{
		OnClick: func() {
			node.Show("Project saved")
		},
	})
	// #endregion toast
	example.Show("toast", 440, 130, save, node)
}
