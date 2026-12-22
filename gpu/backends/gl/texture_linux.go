//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Texture slots, uploads and the image, mesh and text caches.

package gl

import (
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
)

type imageKey struct {
	key     gpu.PixmapKey
	ptr     uintptr
	w, h    int
	format  gpu.PixmapFormat
	nearest bool
}

type imageEntry struct {
	tex      uint32
	slot     int
	volatile bool
}

type textKey struct {
	gen    *gpu.TextGeneration
	family string
	flags  int
	size   float32
	text   string
}

type meshKey struct {
	id      weak.Pointer[gpu.Texture]
	nearest bool
}

type meshEntry struct {
	tex  uint32
	slot int
	gen  uint32
}

// atlasPage is one uploaded glyph-atlas page and the generation it holds.
type atlasPage struct {
	tex  uint32
	slot int
	gen  uint32
}

type textEntry struct {
	tex  uint32
	slot int
	w, h int
	ox   int
	oy   int
}
