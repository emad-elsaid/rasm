// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen places a viewport and an outliner in separate areas.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region screen
	left := area.New(
		"Viewport",
		column.New(column.Opt{}, label.New("3D view", label.Opt{})),
		area.Opt{},
	)
	right := area.New(
		"Outliner",
		column.New(column.Opt{}, label.New("Scene tree", label.Opt{})),
		area.Opt{},
	)
	workspace := screen.New(
		screen.Opt{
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
	left := area.New(
		"Viewport",
		column.New(column.Opt{}, label.New("3D view", label.Opt{})),
		area.Opt{},
	)
	right := area.New(
		"Outliner",
		column.New(column.Opt{}, label.New("Scene tree", label.Opt{})),
		area.Opt{},
	)
	workspace := screen.New(
		screen.Opt{
			Axis:   screen.AxisH,
			Factor: 0.35,
		},
		left,
		right,
	)
	// #endregion screen-alternate
	example.Show("Screen alternate", 780, 360, workspace)
}
