// SPDX-License-Identifier: GPL-3.0-or-later

// Package box groups children on a themed background.
package box

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/vertical"
)

// Box groups a column of children on a themed background.
type Box struct {
	kit.Base
	kit.StackLayout
}

// New creates a box with options.
func New(o Opt, children ...kit.Widget) *Box {
	box := &Box{}
	box.Padding = kit.IRound(0.3 * float32(kit.Unit()))

	return kit.InitStack(box, o, children)
}

// WidgetInfo returns the box widget's class metadata.
func (*Box) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "box"}
}

// Measure computes the natural size of the enclosed column.
func (w *Box) Measure(rd *kit.Renderer) (int, int) {
	return vertical.Measure(rd, &w.Base, &w.StackLayout)
}

// Arrange stacks children within the box padding.
func (w *Box) Arrange(rd *kit.Renderer) {
	vertical.Arrange(rd, &w.Base, &w.StackLayout)
}

// Draw paints the themed background with the configured corners.
func (w *Box) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	box := rd.ThemeSnapshot().Box
	rd.WidgetBox(&box, kit.NodeRect(n), n.Corners, nil)
}
