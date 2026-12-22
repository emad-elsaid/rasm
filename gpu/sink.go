// SPDX-License-Identifier: GPL-3.0-or-later

// Sink coordinates use model space and colors use straight RGBA components in [0, 1].

package gpu

import (
	"fmt"
)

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
	Mesh(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32)
	EndFrame() error
}

type alphaSink interface {
	SetAlpha(bool)
}

type textResourceSink interface {
	SetTextResources(*TextResources)
}

// FuncSink adapts callbacks to Sink, using no-ops for unsupported operations.
type FuncSink struct {
	Device               Device
	DrawTargetFunc       func([4]float32, Target, float32) error
	BeginFrameFunc       func(viewportW, viewportH int)
	ScissorFunc          func(x, y, w, h int)
	ClearRectFunc        func(x, y, w, h int, rgba [4]float32)
	TrianglesFunc        func(coords [][2]float32, colors [][4]float32)
	LinesFunc            func(coords [][2]float32, colors [][4]float32)
	PointsFunc           func(coords [][2]float32, colors [][4]float32, size float32)
	SetTextResourcesFunc func(*TextResources)
	FontFunc             func(family string, flags int)
	MeasureTextFunc      func(family string, flags int, size float32, text string) (float32, bool)
	ImageFunc            func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	TextFunc             func(x, y float32, text string, size float32, rgba [4]float32)
	MeshFunc             func(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32)
	EndFrameFunc         func() error
	SampleFunc           func(x, y int) (uint32, bool)
	SetAlphaFunc         func(bool)
	// BorrowTriangles permits reusing generated vertex slices as soon as TrianglesFunc returns.
	BorrowTriangles bool
}

// SetTextResources binds the font registry used for measurement and drawing.
func (s *FuncSink) SetTextResources(text *TextResources) {
	if s != nil && s.SetTextResourcesFunc != nil {
		s.SetTextResourcesFunc(text)
	}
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
func (s *FuncSink) Mesh(v []MeshVertex, i []uint32, tex *Texture, flags int, ox, oy float32) {
	if s != nil && s.MeshFunc != nil {
		s.MeshFunc(v, i, tex, flags, ox, oy)
	}
}

// EndFrame forwards the frame boundary.
func (s *FuncSink) EndFrame() error {
	if s != nil && s.EndFrameFunc != nil {
		return s.EndFrameFunc()
	}

	return nil
}

// ExecuteCommand replays an operation into a Sink, including frame and state calls.
func (s *FuncSink) ExecuteCommand(c DrawingCommand) error {
	if c.Fonts != nil {
		s.SetTextResources(c.Fonts)
	}

	switch c.Kind {
	case CommandBeginFrame:
		s.BeginFrame(c.Width, c.Height)
	case CommandScissor:
		s.Scissor(c.Rect[0], c.Rect[1], c.Rect[2], c.Rect[3])
	case CommandClearRect:
		s.ClearRect(c.Rect[0], c.Rect[1], c.Rect[2], c.Rect[3], c.Color)
	case CommandTriangles:
		s.Triangles(c.Coords, c.Colors)
	case CommandLines:
		s.Lines(c.Coords, c.Colors)
	case CommandPoints:
		s.Points(c.Coords, c.Colors, c.Size)
	case CommandFont:
		s.Font(c.Family, c.FontFlags)
	case CommandImage:
		s.Image(c.X, c.Y, c.W, c.H, c.Pixmap, c.Source, c.Alpha, c.Flags)
	case CommandText:
		s.Text(c.X, c.Y, c.Text, c.Size, c.Color)
	case CommandMesh:
		s.Mesh(c.Vertices, c.Indices, c.Texture, c.Flags, c.OffsetX, c.OffsetY)
	case CommandEndFrame:
		return s.EndFrame()
	case CommandSetAlpha:
		s.SetAlpha(c.AlphaOn)
	default:
		return fmt.Errorf("gpu: unknown drawing command kind %d", c.Kind)
	}

	return nil
}

var _ Sink = (*FuncSink)(nil)
