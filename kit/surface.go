// The presentation surface: what a window or headless frame buffer exposes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "github.com/emad-elsaid/bui-go/gpu"

// Surface is one drawable target.
type Surface interface {
	Size() (w, h int)
	Resize(w, h int)
	Present(regions []Rect, r *gpu.Raster)
	Close()
}

// HeadlessSurface is the no-window surface for tests and embedding.
type HeadlessSurface struct {
	w, h   int
	raster *gpu.Raster
	frames int
}

// NewHeadlessSurface returns an empty surface.
func NewHeadlessSurface(w, h int) *HeadlessSurface {
	return &HeadlessSurface{w: max(1, w), h: max(1, h)}
}

// Size returns the surface size.
func (s *HeadlessSurface) Size() (int, int) { return s.w, s.h }

// Resize changes the surface size.
func (s *HeadlessSurface) Resize(w, h int) { s.w, s.h = max(1, w), max(1, h) }

// Present keeps the last presented raster.
func (s *HeadlessSurface) Present(_ []Rect, r *gpu.Raster) {
	s.raster = r
	s.frames++
}

// Raster returns the last presented raster.
func (s *HeadlessSurface) Raster() *gpu.Raster { return s.raster }

// Frames reports how many times Present ran.
func (s *HeadlessSurface) Frames() int { return s.frames }

// Close drops the presented raster.
func (s *HeadlessSurface) Close() { s.raster = nil }

// Size is the window size in device pixels.
func (w *Window) Size() (int, int) { return w.GetSize() }

// Resize changes the window size.
func (w *Window) Resize(width, height int) { w.SetSize(width, height) }

// Present presents the window's current damage.
func (w *Window) Present(_ []Rect, r *gpu.Raster) {
	if r == nil || r == w.raster {
		w.present(false)
	}
}

var (
	_ Surface = (*HeadlessSurface)(nil)
	_ Surface = (*Window)(nil)
)
