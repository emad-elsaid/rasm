//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Texture slots, uploads and the image, mesh and text caches.

package gl

type imageEntry struct {
	tex  uint32
	slot int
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
