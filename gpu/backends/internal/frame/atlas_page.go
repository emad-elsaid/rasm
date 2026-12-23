// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// AtlasPage is one RGBA8 coverage page. Pix is premultiplied white
// coverage: R, G, B and A all hold the mask value.
type AtlasPage struct {
	W, H  int
	Pix   []byte
	Gen   uint32 // bumps on every glyph added
	x     int
	y     int
	shelf int
	dirty [4]int // x, y, w, h added since the presenter uploaded
}

// DirtyRect returns the region changed since the last upload.
func (p *AtlasPage) DirtyRect() (x, y, w, h int, ok bool) {
	if p.dirty[2] <= 0 || p.dirty[3] <= 0 {
		return 0, 0, 0, 0, false
	}

	return p.dirty[0], p.dirty[1], p.dirty[2], p.dirty[3], true
}

// ClearDirty marks the page fully uploaded.
func (p *AtlasPage) ClearDirty() {
	p.dirty = [4]int{}
}

// markDirty unions a rectangle into the page's pending upload rect.
func (p *AtlasPage) markDirty(x, y, w, h int) {
	if p.dirty[2] <= 0 || p.dirty[3] <= 0 {
		p.dirty = [4]int{x, y, w, h}

		return
	}

	x0, y0 := min(p.dirty[0], x), min(p.dirty[1], y)
	x1 := max(p.dirty[0]+p.dirty[2], x+w)
	y1 := max(p.dirty[1]+p.dirty[3], y+h)

	p.dirty = [4]int{x0, y0, x1 - x0, y1 - y0}
}
