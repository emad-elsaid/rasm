// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover-open opens a settings popover after laying out its anchor.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region popover-open
	pop := rasm.Init(&popover.Popover{
		String: "Settings", Icon: icons.Preferences(),
		Content: []rasm.Widget{
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Wireframe"}, Value: 1}),
			rasm.Init(&slider.Slider{Label: text.Text{String: "Size"}, Value: 0.5}),
			rasm.Init(&text.Text{String: "Popover body"}),
		},
	})
	a := app.New()
	window := a.NewWindowWith(
		"Popover",
		[2]int{520, 260},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{pop}}),
	)
	window.RenderRaster(520, 260, true)

	x, y := pop.Box().X+pop.Box().W/2, pop.Box().Y+pop.Box().H/2
	window.Ctx.Press(x, y, 0)
	window.Ctx.Release(x, y, 0)
	// #endregion popover-open
	example.Run(window)
}
