//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Textures, uploads and the image, mesh, text and glyph caches.

package vulkan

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

// textEntry is an uploaded glyph mask and its quad layout.
type textEntry struct {
	slot   int
	w, h   int
	ox, oy int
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
