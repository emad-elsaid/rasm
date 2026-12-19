// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

type preview struct {
	kit.Base
	i *Inspector
}

func (p *preview) Measure(*kit.Renderer) (int, int) {
	return p.i.raster.Width(), p.i.raster.Height()
}

func (p *preview) Press(e *kit.InputEvent) int {
	if p.W <= 0 || p.H <= 0 {
		return 0
	}
	width, height := p.Measure(nil)
	x, y := e.Lx*width/p.W, e.Ly*height/p.H
	p.i.selectNode(p.i.ctx.InspectAt(x, y))

	return 1
}

func (p *preview) Draw(rd *kit.Renderer) {
	r := rd.R
	if r == nil {
		return
	}
	rd.ClipPush(p.X, p.Y, p.W, p.H)
	defer rd.ClipPop()

	width, height := p.Measure(rd)
	if width <= 0 || height <= 0 || r == p.i.raster {
		return
	}
	x, y, w, h := float32(p.X), float32(p.Y), float32(p.W), float32(p.H)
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
