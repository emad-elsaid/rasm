// The glyph atlas packer shared by the native presenters: one RGBA8 page
// per shelf-packed texture, with each glyph mask uploaded once and drawn as
// its own quad. Pure Go, so packing and fallback are testable headless.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"math"

	"github.com/emad-elsaid/rasm/gpu"
)

const (
	// DefaultAtlasSize is the page side in pixels for UI text.
	DefaultAtlasSize = 512
	atlasBytes       = 8 << 20
	minPageCost      = 64 << 10 // Reserve space for per-texture GPU allocation overhead.
)

// GlyphKey identifies one rasterized glyph: the font request, the rune and
// the pen's 1/64 px phase (which changes the coverage mask).
type GlyphKey struct {
	Family string
	Flags  int
	Size   float32
	R      rune
	Phase  int
}

// AtlasEntry is a glyph's rectangle in a page.
type AtlasEntry struct {
	Page int
	X, Y int
	W, H int
}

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

// GlyphAtlas shelf-packs glyph masks into pages.
type GlyphAtlas struct {
	Size     int
	MaxPages int
	Pages    []*AtlasPage
	entries  map[GlyphKey]AtlasEntry
	gen      *gpu.TextGeneration
}

// NewGlyphAtlas budgets 8 MiB of pages, or one larger explicitly requested texture.
func NewGlyphAtlas(size int) *GlyphAtlas {
	return NewGlyphAtlasWithBudget(size, atlasBytes)
}

// NewGlyphAtlasWithBudget keeps at least one valid page, using the default budget when nonpositive.
func NewGlyphAtlasWithBudget(size, budget int) *GlyphAtlas {
	if budget <= 0 {
		budget = atlasBytes
	}

	n := gpu.TextureBytes(size, size)
	if n == 0 {
		size = DefaultAtlasSize
		for size > 1 && gpu.TextureBytes(size, size) == 0 {
			size /= 2
		}

		n = gpu.TextureBytes(size, size)
	}

	return &GlyphAtlas{
		Size: size, MaxPages: max(1, budget/max(minPageCost, n)),
		entries: map[GlyphKey]AtlasEntry{},
	}
}

// Len returns the number of cached glyphs.
func (a *GlyphAtlas) Len() int {
	return len(a.entries)
}

// Lookup returns a cached glyph rectangle.
func (a *GlyphAtlas) Lookup(k GlyphKey) (AtlasEntry, bool) {
	e, ok := a.entries[k]

	return e, ok
}

// Add copies a W x H coverage mask into the atlas at a shelf position,
// growing pages until MaxPages. It returns false when the glyph is larger
// than a page or every page is full; the caller then falls back to the
// whole-run mask.
func (a *GlyphAtlas) Add(k GlyphKey, mask []byte, w, h int) (AtlasEntry, bool) {
	if e, ok := a.entries[k]; ok {
		return e, true
	}

	size := a.Size
	if gpu.TextureBytes(size, size) == 0 || !TextureFits(w, h, size) {
		return AtlasEntry{}, false
	}

	if len(mask) < w*h {
		return AtlasEntry{}, false
	}

	for {
		if len(a.Pages) > 0 {
			if e, ok := placeGlyph(a.Pages[len(a.Pages)-1], len(a.Pages)-1, mask, w, h); ok {
				a.entries[k] = e

				return e, true
			}
		}

		if len(a.Pages) >= a.MaxPages {
			return AtlasEntry{}, false
		}

		p, ok := newAtlasPage(size)
		if !ok {
			return AtlasEntry{}, false
		}

		a.Pages = append(a.Pages, p)
	}
}

// newAtlasPage allocates one RGBA8 page with checked side arithmetic, so a
// huge side cannot wrap Size*Size*4 into a small buffer.
func newAtlasPage(size int) (*AtlasPage, bool) {
	n := gpu.TextureBytes(size, size)
	if n == 0 {
		return nil, false
	}

	return &AtlasPage{W: size, H: size, Pix: make([]byte, n)}, true
}

// placeGlyph tries the page's current shelf and starts a new shelf when the
// row is full. One pixel of gutter keeps neighbouring masks apart.
func placeGlyph(p *AtlasPage, index int, mask []byte, w, h int) (AtlasEntry, bool) {
	if p.x+w > p.W {
		p.x, p.y, p.shelf = 0, p.y+p.shelf+1, 0
	}

	if p.y+h > p.H {
		return AtlasEntry{}, false
	}

	e := AtlasEntry{Page: index, X: p.x, Y: p.y, W: w, H: h}
	for y := range h {
		src := mask[y*w : y*w+w]

		dst := p.Pix[((p.y+y)*p.W+p.x)*4 : ((p.y+y)*p.W+p.x+w)*4]
		for x, cov := range src {
			dst[4*x+0], dst[4*x+1], dst[4*x+2], dst[4*x+3] = cov, cov, cov, cov
		}
	}

	p.x += w + 1

	p.shelf = max(p.shelf, h)
	p.markDirty(e.X, e.Y, e.W, e.H)

	p.Gen++

	return e, true
}

// UV maps an entry to normalized page coordinates.
func (a *GlyphAtlas) UV(e AtlasEntry) [4]float32 {
	if e.Page < 0 || e.Page >= len(a.Pages) {
		return [4]float32{0, 0, 1, 1}
	}

	p := a.Pages[e.Page]
	if p.W <= 0 || p.H <= 0 {
		return [4]float32{0, 0, 1, 1}
	}

	return [4]float32{
		float32(e.X) / float32(p.W), float32(e.Y) / float32(p.H),
		float32(e.X+e.W) / float32(p.W), float32(e.Y+e.H) / float32(p.H),
	}
}

// Reset drops every cached glyph and page, for a font generation change.
func (a *GlyphAtlas) Reset() {
	clear(a.Pages)

	a.Pages = a.Pages[:0]
	clear(a.entries)
}

// Stale reports whether the font generation changed since the last call.
func (a *GlyphAtlas) Stale(text *gpu.TextResources) bool {
	gen := text.TextGeneration()
	if gen == a.gen {
		return false
	}

	stale := a.gen != nil

	a.gen = gen

	return stale
}

// DrawGlyphs queues one quad per glyph of text; pageSlot uploads page i and
// returns its draw slot (negative on failure). False means fall back.
func (a *GlyphAtlas) DrawGlyphs(b *Builder, x, y float32, text string, size float32,
	rgba [4]float32, pageSlot func(i int, p *AtlasPage) int,
) bool {
	family, flags := b.FontFamily(), b.FontFlags()
	if flags&int(gpu.TextModeMask) != 0 || a.gen != b.TextResources().TextGeneration() {
		return false
	}

	run, _ := b.TextResources().PrepareText(family, flags, size, text)
	if run == nil {
		return false
	}

	glyphs := run.Glyphs()
	if len(glyphs) == 0 {
		return false
	}

	entries := make([]AtlasEntry, len(glyphs))
	for i, g := range glyphs {
		k := GlyphKey{Family: family, Flags: flags, Size: size, R: g.R, Phase: g.Phase}
		e, ok := a.Lookup(k)

		if !ok {
			if e, ok = a.Add(k, g.Mask, g.W, g.H); !ok {
				return false
			}
		}

		entries[i] = e
	}

	slots := make([]int, len(a.Pages))
	for i, p := range a.Pages {
		if slots[i] = pageSlot(i, p); slots[i] < 0 {
			return false
		}
	}

	ox, oy := run.Origin()
	qx := float32(math.Floor(float64(x)+0.5)) - float32(ox)

	qy := float32(math.Floor(float64(y)+0.5)) - float32(oy)
	for i, g := range glyphs {
		b.TexturedQuad(
			[4]float32{qx + float32(g.X), qy + float32(g.Y), float32(g.W), float32(g.H)},
			a.UV(entries[i]), rgba, slots[entries[i].Page])
	}

	return true
}
