// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-screen divides a screen into a viewport and an outliner.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-screen
	viewport := area.New("3D Viewport",
		column.New(column.Opt{}, text.New("Viewport body", text.Opt{})),
		area.Opt{Header: []rasm.Widget{
			text.New("View", text.Opt{}),
			text.New("Object Mode", text.Opt{}),
		}},
	)
	outliner := area.New("Outliner",
		column.New(column.Opt{}, text.New("Scene", text.Opt{}),
			text.New("Camera", text.Opt{}),
			text.New("Light", text.Opt{}),
		),
		area.Opt{Header: []rasm.Widget{
			text.New("Outliner", text.Opt{}),
		}},
	)
	workspace := screen.New(screen.Opt{
		Axis:   screen.AxisV,
		Factor: 0.6,
	}, viewport, outliner)
	// #endregion tour-screen
	example.ShowFilled("tour-screen", 800, 400, workspace)
}
