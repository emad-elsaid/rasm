// The GPU seam: render-backend dispatch for hosts that bring their own
// renderer. Faithful port of upstream gpu/include/GPU_backend_sink.h.
// The null backend that feeds it (gpu/intern/gpu_null.c) waits for the
// GPU backend phase; the contract is here first.
//
// Coordinates: 2D positions in the current model space (identity matrices
// give pixel coordinates). Colors: RGBA floats 0..1, premultiplication
// not applied.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

// Sink receives the toolkit's immediate-mode primitives. It is the
// single integration point that makes BUI renderable with any
// technology: a QPainter backend, an SVG recorder, a terminal grid.
// Nil fields are optional and skipped, as C's NULL callbacks.
// The user pointer became closure captures.
type Sink struct {
	BeginFrame func(viewportW, viewportH int)
	Scissor    func(x, y, w, h int) // w/h <= 0 removes the clip
	Triangles  func(coords [][2]float32, colors [][4]float32)
	Lines      func(coords [][2]float32, colors [][4]float32) // count endpoints
	Points     func(coords [][2]float32, colors [][4]float32, size float32)
	Text       func(x, y float32, text string, size float32, rgba [4]float32)
	EndFrame   func()
}

var (
	gSink                  *Sink
	gViewportW, gViewportH int
)

// SinkSet installs a sink, replacing any previous one. Nil restores the
// pure null backend, which discards all geometry.
func SinkSet(s *Sink) { gSink = s }

// SinkGet returns the installed sink, or nil.
func SinkGet() *Sink { return gSink }

// ViewportSizeSet records the active viewport; the sink receives it in
// BeginFrame. Zero width or height means unknown.
func ViewportSizeSet(width, height int) { gViewportW, gViewportH = width, height }
