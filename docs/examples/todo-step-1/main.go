// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-1
	app := ui.NewWith("To-do", [2]int{420, 220}, ui.AppOpts{},
		widgets.Label("My tasks"),
	)
	// #endregion todo-step-1
	example.Run(app)
}
