// Package example runs documentation examples.
// SPDX-License-Identifier: GPL-3.0-or-later
package example

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/ui"
)

// Run opens app.
func Run(app *ui.App) {
	defer app.Close()
	_ = host.SetRenderer("software") // docs keep the deterministic ImageData path
	_ = app.Run()                    // the example has no error UI
}

// Show wraps children in a padded app, then runs it.
func Show(name string, w, h int, children ...*kit.Node) {
	Run(ui.NewApp(name, [2]int{w, h}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	}, children...))
}
