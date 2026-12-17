// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-screen divides a screen into a viewport and an outliner.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
)

func main() {
	// #region tour-screen
	viewport := area.New("3D Viewport",
		column.New(column.Opt{}, label.New("Viewport body", label.Opt{})),
		area.Opt{Header: []kit.Widget{
			label.New("View", label.Opt{}),
			label.New("Object Mode", label.Opt{}),
		}},
	)
	outliner := area.New("Outliner",
		column.New(column.Opt{}, label.New("Scene", label.Opt{}),
			label.New("Camera", label.Opt{}),
			label.New("Light", label.Opt{}),
		),
		area.Opt{Header: []kit.Widget{
			label.New("Outliner", label.Opt{}),
		}},
	)
	screen := screen.New(screen.Opt{
		Fill:   true,
		Axis:   screen.AxisV,
		Factor: 0.6,
	}, viewport, outliner)
	// #endregion tour-screen
	example.Show("tour-screen", 800, 400, screen)
}
