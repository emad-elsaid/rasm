// SPDX-License-Identifier: GPL-3.0-or-later

// The presentation surface: what a window or headless frame buffer exposes.

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/gpu"
)

// Surface is one drawable target.
type Surface interface {
	Size() (w, h int)
	Resize(w, h int)
	Present(regions []image.Rectangle, r *gpu.Raster) error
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
func (s *HeadlessSurface) Size() (width, height int) {
	return s.w, s.h
}

// Resize changes the surface size.
func (s *HeadlessSurface) Resize(w, h int) {
	s.w, s.h = max(1, w), max(1, h)
}

// Present keeps the last presented raster.
func (s *HeadlessSurface) Present(_ []image.Rectangle, r *gpu.Raster) error {
	s.raster = r
	s.frames++

	return nil
}

// Raster returns the last presented raster.
func (s *HeadlessSurface) Raster() *gpu.Raster {
	return s.raster
}

// Frames reports how many times Present ran.
func (s *HeadlessSurface) Frames() int {
	return s.frames
}

// Close drops the presented raster.
func (s *HeadlessSurface) Close() {
	s.raster = nil
}

var _ Surface = (*HeadlessSurface)(nil)
