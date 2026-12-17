// Image widget plugin: the "image" class over the kernel image cache.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import "github.com/emad-elsaid/bui-go/kit"

// Measure is image_measure: the source's size, else one unit.
func (w *Image) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	if w, h, ok := n.ImageSize(); ok {
		return w, h
	}

	return rd.Unit(), rd.Unit()
}

// Draw is image_draw.
func (w *Image) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.DrawNodeImageFit(n, n.ImageFit, n.ImageFrame, box, kit.AlphaOr(n, 1, 0.5))
}

// Image displays the image attached to its node.
type Image struct{ kit.Base }

// WidgetInfo exposes the image as noninteractive content.
func (*Image) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "image", A11yRole: kit.RoleImage}
}
