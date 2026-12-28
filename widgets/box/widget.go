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

// New creates a box with options.
func New(o Opt, children ...rasm.Widget) *Box {
	box := &Box{}
	layout := flex.Opt{Opt: o.Opt, Gap: o.Spacing, Join: o.Align, Items: o.Items, Direction: flex.Column}
	box.InitFor(box, layout, children)

	box.Padding = o.Padding

	if o.Padding == 0 {
		box.SetPaddingUnits(0.3)
	}

	return box
}

// WidgetInfo returns the box widget's class metadata.
func (*Box) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "box"}
}

// Draw paints the themed background with the configured corners.
func (w *Box) Draw(rd *rasm.Renderer) {
	DrawBackground(rd, &w.Base)
}

// DrawBackground paints the themed box behind a composite control.
func DrawBackground(rd *rasm.Renderer, n *rasm.Base) {
	box := rd.ThemeSnapshot().Box
	rd.Box(rasm.NodeRect(n), n.Corners, &box)
}
