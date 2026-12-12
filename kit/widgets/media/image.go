// Image widget plugin: the "image" class over the kernel image cache.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package media

import "github.com/emad-elsaid/bui-go/kit"

// imageMeasure is image_measure: the source's size, else one unit.
func imageMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if w, h, ok := kit.NodeImageSize(n); ok {
		return w, h
	}
	return kit.Unit(), kit.Unit()
}

// imageDraw is image_draw.
func imageDraw(rd *kit.Renderer, n *kit.Node) {
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.DrawNodeImageFit(n, n.ImageFit, n.ImageFrame, box, kit.AlphaOr(n, 1, 0.5))
}

var imageClass = &kit.Class{
	Name: "image", A11yRole: kit.RoleImage, Measure: imageMeasure, Draw: imageDraw,
}
