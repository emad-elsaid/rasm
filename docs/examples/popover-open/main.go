// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-open opens a settings popover after laying out its anchor.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/slider"
)

func main() {
	// #region popover-open
	pop := popover.New("Settings", popover.Opt{Icon: icons.Preferences()},
		checkbox.New("Wireframe", true, checkbox.Opt{}),
		slider.New("Size", 0.5, slider.Opt{}),
		label.New("Popover body", label.Opt{}),
	)
	a := app.New()
	window := a.NewWindowWith("Popover", [2]int{520, 260}, app.Opts{}, column.New(column.Opt{Padding: 16}, pop))
	window.RenderRaster(520, 260, true)

	x, y := pop.X+pop.W/2, pop.Y+pop.H/2
	window.Ctx.Press(x, y, 0)
	window.Ctx.Release(x, y, 0)
	// #endregion popover-open
	example.Run(window)
}
