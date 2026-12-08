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

import "sync"

// Sink receives the toolkit's immediate-mode primitives. It is the
// single integration point that makes BUI renderable with any
// technology: a QPainter backend, an SVG recorder, a terminal grid.
// Nil fields are optional and skipped, as C's NULL callbacks.
// The user pointer became closure captures.
// Font is a Go extension: the raster's SetFont state, so a host that
// renders text can use the same face and style. Upstream's sink carries
// no font because its hosts own text rendering outright. Image is the
// same kind of extension: a full pixmap draw for hosts that upload
// textures; without it the stream emits the quad's average color.
type Sink struct {
	BeginFrame func(viewportW, viewportH int)
	Scissor    func(x, y, w, h int)                  // w/h <= 0 removes the clip
	ClearRect  func(x, y, w, h int, rgba [4]float32) // the C's GPU_clear
	Triangles  func(coords [][2]float32, colors [][4]float32)
	Lines      func(coords [][2]float32, colors [][4]float32) // count endpoints
	Points     func(coords [][2]float32, colors [][4]float32, size float32)
	Font       func(family string, flags int)
	Image      func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	Text       func(x, y float32, text string, size float32, rgba [4]float32)
	EndFrame   func()
}

var sinkMu sync.Mutex

var (
	gSink                  *Sink
	gViewportW, gViewportH int
)

// SinkSet installs the C global sink, replacing any previous one. Nil
// restores the pure null backend. Raster.AttachSink is the per-raster
// seam and does not consult this global; the Go port avoids shared sink
// state. Hosts that want the global form can set both.
func SinkSet(s *Sink) {
	sinkMu.Lock()
	gSink = s
	sinkMu.Unlock()
}

// SinkGet returns the installed global sink, or nil.
func SinkGet() *Sink {
	sinkMu.Lock()
	defer sinkMu.Unlock()
	return gSink
}

// ViewportSizeSet records the global viewport (the C seam). Rasters pass
// their own size to BeginFrame, so the stream does not read this.
func ViewportSizeSet(width, height int) {
	sinkMu.Lock()
	gViewportW, gViewportH = width, height
	sinkMu.Unlock()
}
