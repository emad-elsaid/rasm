// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-open opens a settings popover after laying out its anchor.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
)

func main() {
	// #region popover-open
	pop := popover.New("Settings", popover.Opt{Icon: "PREFERENCES"},
		checkbox.New("Wireframe", true, checkbox.Opt{}),
		slider.New("Size", 0.5, slider.Opt{}),
		label.New("Popover body", label.Opt{}),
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
