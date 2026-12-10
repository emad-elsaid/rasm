// Image widget plugin: the "image" class over the kernel image cache.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package image

import "github.com/emad-elsaid/bui-go/kit"

func init() { kit.RegisterClass(imageClass) }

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

// imageBehaviour is the image class.
type imageBehaviour struct{}

func (imageBehaviour) ClassName() string { return "image" }
func (imageBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return imageMeasure(rd, n)
}
func (imageBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { imageDraw(rd, n) }

var imageClass = kit.NewClass(imageBehaviour{}, kit.ClassMeta{A11yRole: kit.RoleImage, Caps: kit.CapImageSource})
