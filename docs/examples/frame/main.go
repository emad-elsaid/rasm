// SPDX-License-Identifier: GPL-3.0-or-later

// Command frame demonstrates Frame.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region frame
	name := label.New("Name", label.Opt{})
	form := frame.New(name)
	form.SetChildLayout(name, frame.Item{Manager: frame.GeomGrid, Sticky: rasm.AnchorW})
	form.SetGridWeight(1, 0, 1, 120)
	// #endregion frame
	example.Show("frame", 480, 300, form)
}
