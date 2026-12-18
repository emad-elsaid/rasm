// SPDX-License-Identifier: GPL-3.0-or-later

// Command inspector steps a headless widget tree and displays its state in another window.
package main

import (
	"log"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/inspector"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

func main() {
	const width, height = 560, 180
	check := checkbox.New("Snap to grid", true, checkbox.Opt{})
	group := panel.New("Viewport", panel.Opt{}, check, meter.New(0.65, meter.Opt{}))
	ui := coretest.New(column.New(column.Opt{Padding: 10}, group), width, height)
	defer ui.Close()
	r := gpu.NewRaster(width, height)
	view := inspector.Attach(ui.Ctx, r)
	defer view.Close()
	view.Strict = true
	refresh := func() {
		ui.Ctx.Render(r, width, height, false)
		view.Refresh()
	}
	refresh()

	controls := row.New(row.Opt{},
		button.New("Toggle panel", button.Opt{OnClick: func() {
			ui.Click(group.X+10, group.Y+10, 0)
			refresh()
		}}),
		button.New("Step 16 ms", button.Opt{OnClick: func() {
			ui.Advance(16 * time.Millisecond)
			refresh()
		}}),
		button.New("Finish", button.Opt{OnClick: func() {
			ui.Advance(time.Second)
			refresh()
		}}),
	)
	window := app.NewAppWith("Widget inspector", [2]int{600, 560}, app.AppOpts{}, controls, view.Panel)
	defer window.Close()
	if err := window.Run(); err != nil {
		log.Print(err)
	}
}
