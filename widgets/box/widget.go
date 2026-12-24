// SPDX-License-Identifier: GPL-3.0-or-later

// Package box groups children on a themed background.
package box

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// Box groups a column of children on a themed background.
type Box struct {
	rasm.Base
	rasm.StackLayout
}

// New creates a box with options.
func New(o Opt, children ...rasm.Widget) *Box {
	box := rasm.InitStack(&Box{}, rasm.StackOpt(o), children)
	if o.Padding == 0 {
		box.SetPaddingUnits(0.3)
	}

	return box
}

// WidgetInfo returns the box widget's class metadata.
func (*Box) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "box"}
}

// Measure computes the natural size of the enclosed column.
func (w *Box) Measure(rd *rasm.Renderer) (float32, float32) {
	return column.Measure(rd, &w.Base, &w.StackLayout)
}

// Arrange stacks children within the box padding.
func (w *Box) Arrange(rd *rasm.Renderer) {
	column.Arrange(rd, &w.Base, &w.StackLayout)
}

// Draw paints the themed background with the configured corners.
func (w *Box) Draw(rd *rasm.Renderer) {
	n := w.BaseWidget()
	box := rd.ThemeSnapshot().Box
	rd.Control(&box).Box(rasm.NodeRect(n), n.Corners, nil)
}
