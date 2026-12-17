// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-open opens a settings popover after laying out its anchor.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region popover-open
	pop := menus.NewPopoverButton("Settings", menus.PopoverOpts{Icon: "PREFERENCES"},
		controls.NewCheckbox("Wireframe", true, controls.CheckOpts{}),
		number.NewNumberSlider("Size", 0.5, number.NumberOpts{}),
		kit.NewLabel("Popover body", kit.LabelOpts{}),
	)
	app := app.NewAppWith("Popover", [2]int{520, 260}, app.AppOpts{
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
