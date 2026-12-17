// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen places a viewport and an outliner in separate areas.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region screen
	left := screen.NewAreaWith(
		"Viewport",
		kit.NewColumn(kit.NewLabel("3D view", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	right := screen.NewAreaWith(
		"Outliner",
		kit.NewColumn(kit.NewLabel("Scene tree", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	workspace := screen.NewScreenWith(
		screen.ScreenOpts{
			Axis:   screen.AxisV,
			Factor: 0.65,
		},
		left,
		right,
	)
	// #endregion screen
	example.Show("Screen", 780, 360, workspace)
}

func alternate() {
	// #region screen-alternate
	left := screen.NewAreaWith(
		"Viewport",
		kit.NewColumn(kit.NewLabel("3D view", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	right := screen.NewAreaWith(
		"Outliner",
		kit.NewColumn(kit.NewLabel("Scene tree", kit.LabelOpts{})),
		screen.AreaOpts{},
	)
	workspace := screen.NewScreenWith(
		screen.ScreenOpts{
			Axis:   screen.AxisH,
			Factor: 0.35,
		},
		left,
		right,
	)
	// #endregion screen-alternate
	example.Show("Screen alternate", 780, 360, workspace)
}
