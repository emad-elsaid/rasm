//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Textures, uploads and the image, mesh, text and glyph caches.

package vulkan

import (
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
)

// texture is one sampled image plus its descriptor set.
type texture struct {
	image     uint64
	mem       uint64
	view      uint64
	set       uint64
	pool      *descriptorPool
	w, h      int
	layout    uint32
	dirty     []byte
	dirtyRect [4]int // pending upload rect x, y, w, h; zero means full
}

// textKey identifies one cached glyph run.
type textKey struct {
	gen    *gpu.TextGeneration
	family string
	flags  int
	size   float32
	text   string
}

// textEntry is an uploaded glyph mask and its quad layout.
type textEntry struct {
	slot   int
	w, h   int
	ox, oy int
}

// imageKey identifies a cached pixmap: content key, or slice identity for
// uncached (volatile) pixmaps.
type imageKey struct {
	key     gpu.PixmapKey
	ptr     uintptr
	w, h    int
	format  gpu.PixmapFormat
	nearest bool
}

// meshKey identifies a cached gpu texture at one sampling mode.
type meshKey struct {
	id      weak.Pointer[gpu.Texture]
	nearest bool
}

// entry is a cached texture's draw slot and the generation it was built from.
type entry struct {
	slot int
	gen  uint32
}

// vkAtlasPage is one uploaded glyph-atlas page and its generation.
type vkAtlasPage struct {
	tex  *texture
	slot int
	gen  uint32
}

// retired is a texture evicted mid-frame: it stays addressable until the
// frame's draws finish, then the slot is cleared and the texture released.
type retired struct {
	slot int
	tex  *texture
}
