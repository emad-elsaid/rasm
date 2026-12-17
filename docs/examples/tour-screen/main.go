// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-screen divides a screen into a viewport and an outliner.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
)

func main() {
	// #region tour-screen
	viewport := screen.NewAreaWith("3D Viewport",
		kit.NewColumn(kit.NewLabel("Viewport body", kit.LabelOpts{})),
		screen.AreaOpts{Header: []kit.Widget{
			kit.NewLabel("View", kit.LabelOpts{}),
			kit.NewLabel("Object Mode", kit.LabelOpts{}),
		}},
	)
	outliner := screen.NewAreaWith("Outliner",
		kit.NewColumn(kit.NewLabel("Scene", kit.LabelOpts{}),
			kit.NewLabel("Camera", kit.LabelOpts{}),
			kit.NewLabel("Light", kit.LabelOpts{}),
		),
		screen.AreaOpts{Header: []kit.Widget{
			kit.NewLabel("Outliner", kit.LabelOpts{}),
		}},
	)
	screen := screen.NewScreenWith(screen.ScreenOpts{
		Fill:   true,
		Axis:   screen.AxisV,
		Factor: 0.6,
	}, viewport, outliner)
	// #endregion tour-screen
	example.Show("tour-screen", 800, 400, screen)
}
