// The GPU seam: render-backend dispatch for hosts that bring their own
// renderer. Faithful port of upstream gpu/include/GPU_backend_sink.h.
// The stream that feeds it (gpu/intern/gpu_null.c's primitive conversion
// plus gpu_raster.c's r->gpu branches) is gpu/stream.go.
//
// Coordinates: 2D positions in the current model space (identity matrices
// give pixel coordinates). Colors: RGBA floats 0..1, premultiplication
// not applied.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// Sink receives the toolkit's immediate-mode primitives.
type Sink interface {
	BeginFrame(viewportW, viewportH int)
	Scissor(x, y, w, h int)
	ClearRect(x, y, w, h int, rgba [4]float32)
	Triangles(coords [][2]float32, colors [][4]float32)
	Lines(coords [][2]float32, colors [][4]float32)
	Points(coords [][2]float32, colors [][4]float32, size float32)
	Font(family string, flags int)
	MeasureText(family string, flags int, size float32, text string) (float32, bool)
	Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	Text(x, y float32, text string, size float32, rgba [4]float32)
	Mesh(vtx []MeshVertex, idx []uint32, tex int, flags int, ox, oy float32)
	EndFrame()
}

type alphaSink interface {
	SetAlpha(bool)
}

// FuncSink adapts callbacks to Sink, using no-ops for unsupported operations.
type FuncSink struct {
	BeginFrameFunc  func(viewportW, viewportH int)
	ScissorFunc     func(x, y, w, h int)
	ClearRectFunc   func(x, y, w, h int, rgba [4]float32)
	TrianglesFunc   func(coords [][2]float32, colors [][4]float32)
	LinesFunc       func(coords [][2]float32, colors [][4]float32)
	PointsFunc      func(coords [][2]float32, colors [][4]float32, size float32)
	FontFunc        func(family string, flags int)
	MeasureTextFunc func(family string, flags int, size float32, text string) (float32, bool)
	ImageFunc       func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	TextFunc        func(x, y float32, text string, size float32, rgba [4]float32)
	MeshFunc        func(vtx []MeshVertex, idx []uint32, tex int, flags int, ox, oy float32)
	EndFrameFunc    func()
	SetAlphaFunc    func(bool)
}

// SetAlpha forwards an alpha mode change.
func (s *FuncSink) SetAlpha(on bool) {
	if s != nil && s.SetAlphaFunc != nil {
		s.SetAlphaFunc(on)
	}
}

// BeginFrame forwards the frame dimensions.
func (s *FuncSink) BeginFrame(w, h int) {
	if s != nil && s.BeginFrameFunc != nil {
		s.BeginFrameFunc(w, h)
	}
}

// Scissor forwards a clipping rectangle.
func (s *FuncSink) Scissor(x, y, w, h int) {
	if s != nil && s.ScissorFunc != nil {
		s.ScissorFunc(x, y, w, h)
	}
}

// ClearRect forwards a rectangular clear.
func (s *FuncSink) ClearRect(x, y, w, h int, c [4]float32) {
	if s != nil && s.ClearRectFunc != nil {
		s.ClearRectFunc(x, y, w, h, c)
	}
}

// Triangles forwards colored triangle vertices.
func (s *FuncSink) Triangles(v [][2]float32, c [][4]float32) {
	if s != nil && s.TrianglesFunc != nil {
		s.TrianglesFunc(v, c)
	}
}

// Lines forwards colored line segments.
func (s *FuncSink) Lines(v [][2]float32, c [][4]float32) {
	if s != nil && s.LinesFunc != nil {
		s.LinesFunc(v, c)
	}
}

// Points forwards sized point primitives.
func (s *FuncSink) Points(v [][2]float32, c [][4]float32, size float32) {
	if s != nil && s.PointsFunc != nil {
		s.PointsFunc(v, c, size)
	}
}

// Font forwards a font selection.
func (s *FuncSink) Font(f string, flags int) {
	if s != nil && s.FontFunc != nil {
		s.FontFunc(f, flags)
	}
}

// MeasureText reports whether the backend supplied a width.
func (s *FuncSink) MeasureText(f string, flags int, size float32, text string) (float32, bool) {
	if s == nil || s.MeasureTextFunc == nil {
		return 0, false
	}

	return s.MeasureTextFunc(f, flags, size, text)
}

// Image forwards a scaled pixmap draw.
func (s *FuncSink) Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if s != nil && s.ImageFunc != nil {
		s.ImageFunc(x, y, w, h, img, src, alpha, flags)
	}
}

// Text forwards a positioned text run.
func (s *FuncSink) Text(x, y float32, text string, size float32, c [4]float32) {
	if s != nil && s.TextFunc != nil {
		s.TextFunc(x, y, text, size, c)
	}
}

// Mesh forwards an indexed mesh draw.
func (s *FuncSink) Mesh(v []MeshVertex, i []uint32, tex, flags int, ox, oy float32) {
	if s != nil && s.MeshFunc != nil {
		s.MeshFunc(v, i, tex, flags, ox, oy)
	}
}

// EndFrame forwards the frame boundary.
func (s *FuncSink) EndFrame() {
	if s != nil && s.EndFrameFunc != nil {
		s.EndFrameFunc()
	}
}

var _ Sink = (*FuncSink)(nil)
