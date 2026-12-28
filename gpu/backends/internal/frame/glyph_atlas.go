// SPDX-License-Identifier: GPL-3.0-or-later

// The glyph atlas packer shared by the native presenters: one RGBA8 page
// per shelf-packed texture, with each glyph mask uploaded once and drawn as
// its own quad. Pure Go, so packing and fallback are testable headless.

package frame

import (
	"hash/maphash"
	"math"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"
)

const (
	// DefaultAtlasSize is the page side in pixels for UI text.
	DefaultAtlasSize = 512
	atlasBytes       = 8 << 20
	minPageCost      = 64 << 10 // Reserve space for per-texture GPU allocation overhead.
)

// GlyphAtlas shelf-packs glyph masks into pages.
type GlyphAtlas struct {
	Size     int
	MaxPages int
	Pages    []*AtlasPage
	entries  map[GlyphKey]AtlasEntry
	runs     []atlasRun
	seed     maphash.Seed
	scratch  []atlasGlyph
	slots    []int
	gen      *text.Generation
}

type atlasRun struct {
	key    TextKey
	glyphs []atlasGlyph
}

type atlasGlyph struct {
	x, y  float32
	entry AtlasEntry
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

	clear(a.runs)
}

// Stale reports whether the font generation changed since the last call.
func (a *GlyphAtlas) Stale(resources *text.Resources) bool {
	gen := resources.TextGeneration()
	if gen == a.gen {
		return false
	}

	stale := a.gen != nil

	a.gen = gen

	return stale
}

// DrawGlyphs queues one quad per glyph of text; pageSlot uploads page i and
// returns its draw slot (negative on failure). False means fall back.
func (a *GlyphAtlas) DrawGlyphs(b *Builder, x, y float32, s string, size float32,
	rgba [4]float32, pageSlot func(i int, p *AtlasPage) int,
) bool {
	key := b.TextKey(s, size)
	if key.Flags&int(gpu.TextModeMask&^gpu.TextSnap) != 0 || a.gen != key.Generation {
		return false
	}

	glyphs := a.positioned(b.TextResources(), key)
	if len(glyphs) == 0 {
		return false
	}

	a.slots = slices.Grow(a.slots[:0], len(a.Pages))[:len(a.Pages)]
	for i, p := range a.Pages {
		if a.slots[i] = pageSlot(i, p); a.slots[i] < 0 {
			return false
		}
	}

	qx := float32(math.Floor(float64(x) + 0.5))
	qy := float32(math.Floor(float64(y) + 0.5))

	for _, g := range glyphs {
		left, top := qx+g.x, qy+g.y
		w, h := float32(g.entry.W), float32(g.entry.H)

		if b.clipped {
			c := b.scissor
			if left >= float32(c[0]+c[2]) || top >= float32(c[1]+c[3]) ||
				left+w <= float32(c[0]) || top+h <= float32(c[1]) {
				continue
			}
		}

		b.TexturedQuad([4]float32{left, top, w, h}, a.UV(g.entry), rgba, a.slots[g.entry.Page])
	}

	return true
}

func (a *GlyphAtlas) positioned(resources *text.Resources, key TextKey) []atlasGlyph {
	if len(key.Text)+len(key.Family) > 256 {
		return a.prepare(resources, key)
	}

	if a.runs == nil {
		a.runs = make([]atlasRun, 512)
		a.seed = maphash.MakeSeed()
	}

	// A scan larger than the cache only displaces runs in colliding slots.
	slot := &a.runs[maphash.Comparable(a.seed, key)%uint64(len(a.runs))]
	if slot.key == key {
		return slot.glyphs
	}

	entries := a.prepare(resources, key)
	if len(entries) == 0 || len(entries) > 32 {
		return entries
	}

	key.Text, key.Family = strings.Clone(key.Text), strings.Clone(key.Family)
	slot.key = key
	slot.glyphs = append(slot.glyphs[:0], entries...)

	return slot.glyphs
}

func (a *GlyphAtlas) prepare(resources *text.Resources, key TextKey) []atlasGlyph {
	run, _ := resources.PrepareText(key.Family, key.Flags, key.Size, key.Text)
	glyphs := run.Glyphs()

	if len(glyphs) == 0 {
		return nil
	}

	ox, oy := run.Origin()
	entries := slices.Grow(a.scratch, len(glyphs))[:len(glyphs)]

	if cap(entries) <= 4096 {
		a.scratch = entries[:0]
	}

	for i, g := range glyphs {
		k := GlyphKey{Family: key.Family, Flags: key.Flags, Size: key.Size, R: g.R, Phase: g.Phase}
		if g.Joined != "" {
			k = GlyphKey{Joined: g.Joined, Width: g.W}
		} else if g.Face != nil {
			k = GlyphKey{Face: g.Face, ID: g.ID, Phase: g.Phase, PhaseY: g.PhaseY, Flags: key.Flags}
		}

		e, ok := a.Lookup(k)

		if !ok {
			if e, ok = a.Add(k, g.Mask, g.W, g.H); !ok {
				return nil
			}
		}

		entries[i] = atlasGlyph{float32(g.X - ox), float32(g.Y - oy), e}
	}

	return entries
}
