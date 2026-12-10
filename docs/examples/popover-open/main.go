// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region popover-open
	pop := ui.Popover("Settings", ui.PopoverOpts{Icon: "PREFERENCES"},
		ui.Checkbox("Wireframe", true, ui.CheckOpts{}),
		ui.NumberSlider("Size", 0.5, ui.NumberOpts{}),
		ui.Label("Popover body", ui.LabelOpts{}),
	)
	app := ui.NewApp("Popover", [2]int{520, 260}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	}, pop)
	app.RenderRaster(520, 260, true)
	x, y := pop.X+pop.W/2, pop.Y+pop.H/2
	app.Ctx.Press(x, y, 0)
	app.Ctx.Release(x, y, 0)
	// #endregion popover-open
	example.Save(app, "popover-open", 520, 260)
}
