// SPDX-License-Identifier: GPL-3.0-or-later

// Command frame demonstrates Frame.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region frame
	name := rasm.Init(&text.Text{String: "Name"})
	form := rasm.Init(&frame.Frame{Content: []rasm.Widget{name}})
	form.SetChildLayout(name, frame.Item{Manager: frame.GeomGrid, Sticky: rasm.AnchorW})
	form.SetGridWeight(1, 0, 1, 120)
	// #endregion frame
	example.Show("frame", 480, 300, form)
}
