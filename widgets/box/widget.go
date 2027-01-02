// SPDX-License-Identifier: GPL-3.0-or-later

// Package box groups children on a themed background.
package box

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Box groups a column of children on a themed background.
type Box struct {
	flex.Flex
}

// Init binds the box at its final address.
func (w *Box) Init() {
	if w.Widget() != nil {
		return
	}

	w.Direction = flex.Column
	w.InitFor(w)

	if w.Padding == 0 {
		w.SetPaddingUnits(0.4)
	}
}

// Metadata returns the box widget's class metadata.
func (*Box) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "box"}
}

// Draw paints the themed background with the configured corners.
func (w *Box) Draw(rd *rasm.Renderer) {
	DrawBackground(rd, &w.Base)
}

// DrawBackground paints the themed box behind a composite control.
func DrawBackground(rd *rasm.Renderer, n *rasm.Base) {
	box := rd.ThemeSnapshot().Box

	rd.Background = box.Inner
	rd.Box(rasm.NodeRect(n), n.Corners, &box)
}
