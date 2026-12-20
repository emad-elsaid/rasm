// SPDX-License-Identifier: GPL-3.0-or-later

// Command frame demonstrates Frame.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	// #region frame
	name := label.New("Name", label.Opt{})
	name.SetGeometry(kit.Geom{Manager: kit.GeomGrid, Sticky: kit.AnchorW})
	form := frame.New(name)
	form.SetGridWeight(1, 0, 1, 120)
	// #endregion frame
	example.Show("frame", 480, 300, form)
}
