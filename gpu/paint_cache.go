// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"image"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/text"
)

// PaintCache retains one static, clipped drawing on its owning UI goroutine.
type PaintCache struct {
	before, after []uint32
	ops           []func(*FuncSink)
	stream        *sinkState
	fonts         *text.Generation
	area          image.Rectangle
	width, height int
	alpha         bool
	cost          int
	failed        bool
}

// Draw reuses static content inside the current clip. Reset the cache when content changes.
func (c *PaintCache) Draw(r *Raster, draw func()) {
	area := image.Rect(r.cx0, r.cy0, r.cx1, r.cy1)
	sameTarget := c.width == r.w && c.height == r.h && c.alpha == r.Alpha() && c.stream == r.stream

	if sameTarget && c.failed {
		draw()

		return
	}

	if sameTarget && c.area == area && c.fonts == r.TextResources().TextGeneration() && c.replay(r) {
		return
	}

	c.capture(r, area, draw)
}

func (c *PaintCache) replay(r *Raster) bool {
	area := c.area

	if r.sink != nil {
		s := sinkFunc(r.sink)
		if s == nil || r.stream.capturing {
			return false
		}

		for _, op := range c.ops {
			op(s)

			if r.stream != c.stream {
				return true // The old target is gone; don't redraw into its replacement.
			}
		}

		r.stream.valid = false
		r.SetFont(r.fontFamily, r.fontFlags)

		return true
	}

	if area.Empty() || len(c.after) != area.Dx()*area.Dy() || !area.In(image.Rect(0, 0, r.w, r.h)) {
		return false
	}

	for y := range area.Dy() {
		i := y * area.Dx()
		if !slices.Equal(c.before[i:i+area.Dx()], r.row(area.Min.Y + y)[area.Min.X:area.Max.X]) {
			return false
		}
	}

	for y := range area.Dy() {
		copy(r.row(area.Min.Y + y)[area.Min.X:area.Max.X], c.after[y*area.Dx():])
	}

	return true
}

// Capture draws once and retains at most one megapixel or 4096 native operations.
func (c *PaintCache) capture(r *Raster, area image.Rectangle, draw func()) {
	*c = PaintCache{
		failed: true,
		area:   area,
		width:  r.w,
		height: r.h,
		alpha:  r.Alpha(),
		stream: r.stream,
		fonts:  r.TextResources().TextGeneration(),
	}
	if area.Empty() {
		draw()

		return
	}

	if r.sink != nil {
		c.captureNative(r, draw)

		return
	}

	if area.Dx() > (1<<20)/area.Dy() {
		draw()

		return
	}

	snapshot := func() []uint32 {
		pixels := make([]uint32, 0, area.Dx()*area.Dy())
		for y := area.Min.Y; y < area.Max.Y; y++ {
			pixels = append(pixels, r.row(y)[area.Min.X:area.Max.X]...)
		}

		return pixels
	}

	c.before = snapshot()

	draw()

	c.after = snapshot()
	c.failed = false
}

func (c *PaintCache) captureNative(r *Raster, draw func()) {
	s := sinkFunc(r.sink)
	if s == nil || !s.BorrowTriangles || r.stream.capturing {
		draw()

		return
	}

	c.failed = false

	proxy := *s
	c.record(&proxy, s)
	c.reject(&proxy, s)

	r.sink = &proxy
	c.stream.capturing = true

	defer func() {
		c.stream.capturing = false

		if r.sink == &proxy {
			r.sink = s
		}

		if c.failed {
			c.ops = nil
		}
	}()

	r.stream.valid = false
	proxy.Font(r.fontFamily, r.textFlags(r.fontFlags))
	draw()
}

func (c *PaintCache) record(proxy, s *FuncSink) {
	proxy.ScissorFunc = func(x, y, w, h int) {
		c.add(func(dst *FuncSink) { dst.Scissor(x, y, w, h) })
		s.Scissor(x, y, w, h)
	}
	proxy.FontFunc = func(f string, flags int) {
		c.add(func(dst *FuncSink) { dst.Font(f, flags) })
		s.Font(f, flags)
	}
	proxy.TextFunc = func(x, y float32, value string, size float32, color [4]float32) {
		c.cost += len(value)
		if c.cost <= 1<<20 && !c.failed {
			label := strings.Clone(value)

			c.add(func(dst *FuncSink) { dst.Text(x, y, label, size, color) })
		} else {
			c.failed = true
		}

		s.Text(x, y, value, size, color)
	}
	proxy.TrianglesFunc = func(v [][2]float32, colors [][4]float32) {
		c.cost += len(v)*8 + len(colors)*16
		if c.cost > 1<<20 || c.failed {
			c.failed = true
		} else {
			points, inks := slices.Clone(v), slices.Clone(colors)

			c.add(func(dst *FuncSink) { dst.Triangles(points, inks) })
		}

		s.Triangles(v, colors)
	}

	if s.RoundedRectFunc != nil {
		proxy.RoundedRectFunc = func(p WidgetBase) {
			c.add(func(dst *FuncSink) { dst.RoundedRectFunc(p) })
			s.RoundedRectFunc(p)
		}
	}
}

func (c *PaintCache) reject(proxy, s *FuncSink) {
	proxy.SetAlphaFunc = func(on bool) {
		c.failed = true

		s.SetAlpha(on)
	}
	proxy.SetTextResourcesFunc = func(resources *text.Resources) {
		c.failed = true

		s.SetTextResources(resources)
	}
	proxy.ClearRectFunc = func(x, y, w, h int, color [4]float32) {
		c.failed = true

		s.ClearRect(x, y, w, h, color)
	}
	proxy.LinesFunc = func(v [][2]float32, colors [][4]float32) {
		c.failed = true

		s.Lines(v, colors)
	}
	proxy.PointsFunc = func(v [][2]float32, colors [][4]float32, size float32) {
		c.failed = true

		s.Points(v, colors, size)
	}

	if s.lcdTextFunc != nil {
		proxy.lcdTextFunc = func(x, y float32, run *text.Run, color [4]float32) {
			c.failed = true

			s.lcdText(x, y, run, color)
		}
	}

	if s.ImageFunc != nil {
		proxy.ImageFunc = func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
			c.failed = true

			s.Image(x, y, w, h, img, src, alpha, flags)
		}
	}

	if s.MeshFunc != nil {
		proxy.MeshFunc = func(v []MeshVertex, i []uint32, t *Texture, f int, x, y float32) {
			c.failed = true

			s.Mesh(v, i, t, f, x, y)
		}
	}

	if s.DrawTargetFunc != nil {
		proxy.DrawTargetFunc = func(box [4]float32, t Target, alpha float32) error {
			c.failed = true

			return s.DrawTargetFunc(box, t, alpha)
		}
	}
}

func (c *PaintCache) add(op func(*FuncSink)) {
	if len(c.ops) >= 4096 {
		c.failed = true
	}

	if !c.failed {
		c.ops = append(c.ops, op)
	}
}
