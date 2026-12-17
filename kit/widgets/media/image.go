// Image widget plugin: the "image" class over the kernel image cache.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import "github.com/emad-elsaid/bui-go/kit"

// Measure is image_measure: the source's size, else one unit.
func (w *Image) Measure(rd *kit.Renderer) (int, int) {
	if w, h, ok := w.ImageSize(); ok {
		return w, h
	}

	return rd.Unit(), rd.Unit()
}

// Draw is image_draw.
func (w *Image) Draw(rd *kit.Renderer) {
	box := [4]float32{float32(w.X), float32(w.Y), float32(w.W), float32(w.H)}
	rd.DrawNodeImageFit(&w.Base, w.ImageFit, w.ImageFrame, box, kit.AlphaOr(w, 1, 0.5))
}

// Image displays the image attached to its node.
type Image struct {
	kit.Base
	kit.ImageData
}

// WidgetInfo exposes the image as noninteractive content.
func (*Image) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "image", A11yRole: kit.RoleImage}
}
