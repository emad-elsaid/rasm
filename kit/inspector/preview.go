// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/custom"
)

type preview struct{ i *Inspector }

func (p *preview) NaturalSize() (int, int) {
	return p.i.raster.Width(), p.i.raster.Height()
}

func (p *preview) Event(w *custom.Custom, e *kit.CustomEvent) int {
	if e.Type != kit.CustomPress || w.W <= 0 || w.H <= 0 {
		return 0
	}
	width, height := p.NaturalSize()
	x, y := int(e.X*float32(width)/float32(w.W)), int(e.Y*float32(height)/float32(w.H))
	p.i.selectNode(p.i.ctx.InspectAt(x, y))

	return 1
}

func (p *preview) Draw(_ *custom.Custom, r *gpu.Raster, rect [4]int) {
	width, height := p.NaturalSize()
	if width <= 0 || height <= 0 || r == p.i.raster {
		return
	}
	x, y, w, h := float32(rect[0]), float32(rect[1]), float32(rect[2]), float32(rect[3])
	im := gpu.Pixmap{PX: p.i.raster.Pixels(), W: width, H: height}
	r.DrawImage(x, y, w, h, &im, nil, 1, 0)
	sx, sy := w/float32(width), h/float32(height)

	outline := func(b kit.Rect, c [4]float32) {
		r.FrameRect(x+float32(b.Xmin)*sx, y+float32(b.Ymin)*sy, float32(b.W())*sx, float32(b.H())*sy, 2, c)
	}
	for _, d := range p.i.Last.Regions {
		outline(d, [4]float32{1, 0.55, 0, 0.8})
	}
	if n := p.i.Selected; n != nil {
		outline(kit.R(n.X, n.Y, n.W, n.H), [4]float32{0, 0.9, 1, 1})
	}
}
