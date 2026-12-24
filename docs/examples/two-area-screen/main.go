// SPDX-License-Identifier: GPL-3.0-or-later

// Command two-area-screen splits a timeline and properties into two areas.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/screen"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region two-area-screen
	first := area.New(
		"Timeline",
		column.New(column.Opt{}, label.New("Frames 1–120", label.Opt{})),
		area.Opt{},
	)
	second := area.New(
		"Properties",
		column.New(column.Opt{}, label.New("Transform", label.Opt{})),
		area.Opt{},
	)
	workspace := screen.New(
		screen.Opt{
			Axis:   screen.AxisH,
			Factor: 0.7,
		},
		first,
		second,
	)
	// #endregion two-area-screen
	example.ShowFilled("Two-area screen", 700, 420, workspace)
}

func alternate() {
	// #region two-area-screen-alternate
	first := area.New(
		"Timeline",
		column.New(column.Opt{}, label.New("Frames 1–120", label.Opt{})),
		area.Opt{},
	)
	second := area.New(
		"Properties",
		column.New(column.Opt{}, label.New("Transform", label.Opt{})),
		area.Opt{},
	)
	workspace := screen.New(
		screen.Opt{
			Axis:   screen.AxisV,
			Factor: 0.4,
		},
		first,
		second,
	)
	// #endregion two-area-screen-alternate
	example.ShowFilled("Two-area screen alternate", 700, 420, workspace)
}
