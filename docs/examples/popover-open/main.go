// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-open opens a settings popover after laying out its anchor.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region popover-open
	pop := uipopover.Popover("Settings", uipopover.PopoverOpts{Icon: "PREFERENCES"},
		uiwidgets.Checkbox("Wireframe", true, uiwidgets.CheckOpts{}),
		uiwidgets.NumberSlider("Size", 0.5, uiwidgets.NumberOpts{}),
		uiwidgets.Label("Popover body", uiwidgets.LabelOpts{}),
	)
	app := ui.NewAppWith("Popover", [2]int{520, 260}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, pop)
	app.RenderRaster(520, 260, true)
	x, y := pop.X+pop.W/2, pop.Y+pop.H/2
	app.Ctx.Press(x, y, 0)
	app.Ctx.Release(x, y, 0)
	// #endregion popover-open
	example.Run(app)
}
