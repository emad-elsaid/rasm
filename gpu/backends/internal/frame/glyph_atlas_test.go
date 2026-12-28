// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for glyph-atlas packing, page rollover and fallback.

package frame

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
)

func TestGlyphAtlas_Stale(t *testing.T) {
	first, second := text.NewResources(), text.NewResources()
	atlas := NewGlyphAtlas(128)
	require.False(t, atlas.Stale(first))
	require.False(t, atlas.Stale(first))
	require.True(t, atlas.Stale(second))

	first.RescanFonts()
	require.False(t, atlas.Stale(second))
	second.RescanFonts()
	require.True(t, atlas.Stale(second))
}

func TestGlyphAtlas_DrawGlyphs(t *testing.T) {
	b := &Builder{}
	a := NewGlyphAtlas(256)
	a.Stale(b.TextResources())

	slot := 3
	draw := func(x float32) bool {
		return a.DrawGlyphs(b, x, 28, "Order", 16, [4]float32{1, 1, 1, 1},
			func(_ int, _ *AtlasPage) int { return slot })
	}

	b.Begin(200, 80)
	require.True(t, draw(10))
	require.NotEmpty(t, b.Data())

	original := append([]byte(nil), b.Data()...)

	b.Begin(200, 80)
	b.Scissor(120, 0, 80, 80)
	require.True(t, draw(10))
	require.Empty(t, b.Data())

	slot = -1

	require.False(t, draw(125))
	require.Empty(t, b.Data())

	slot = 5

	require.True(t, draw(125))
	require.NotEqual(t, original, b.Data())
	require.Equal(t, slot, b.Draws()[0].Texture)

	a.Reset()
	b.Begin(200, 80)
	require.True(t, draw(10))
	require.Equal(t, original, b.Data())
	require.Positive(t, a.Len())
}

func TestNewGlyphAtlas(t *testing.T) {
	// TestAtlasPacksGlyphs checks shelf placement, mask bytes, UVs and caching.
	t.Run("AtlasPacksGlyphs", func(t *testing.T) {
		a := NewGlyphAtlas(16)
		k1 := GlyphKey{Family: "Inter", Size: 12, R: 'A', Phase: 3}
		e1, ok := a.Add(k1, maskOf(3, 4, 200), 3, 4)
		require.True(t, ok)
		require.Equal(t, 0, e1.Page)
		require.Equal(t, 0, e1.X)
		require.Equal(t, 0, e1.Y)
		require.Equal(t, 1, a.Len())

		// the same key returns the same rectangle, not a second copy
		e1b, ok := a.Add(k1, maskOf(3, 4, 1), 3, 4)
		require.True(t, ok)
		require.Equal(t, e1, e1b)

		k2 := GlyphKey{Family: "Inter", Size: 12, R: 'B', Phase: 4}
		e2, ok := a.Add(k2, maskOf(5, 2, 99), 5, 2)
		require.True(t, ok)
		require.Equal(t, 0, e2.Page)
		require.Equal(t, 4, e2.X, "one pixel gutter after the first glyph")
		require.Equal(t, 0, e2.Y)
		require.Equal(t, e1, mustLookup(t, a, k1))
		require.Equal(t, e2, mustLookup(t, a, k2))

		p := a.Pages[0]
		require.Equal(t, byte(200), p.Pix[(e1.Y*p.W+e1.X)*4])
		require.Equal(t, byte(200), p.Pix[(e1.Y*p.W+e1.X)*4+3])
		require.Equal(t, byte(0), p.Pix[(e1.Y*p.W+e1.X+3)*4], "the gutter stays clear")
		require.Equal(t, byte(99), p.Pix[(e2.Y*p.W+e2.X)*4])

		uv := a.UV(e1)
		require.InDelta(t, 0, uv[0], 1e-9)
		require.InDelta(t, 3.0/16.0, uv[2], 1e-9)
		require.InDelta(t, 4.0/16.0, uv[3], 1e-9)
	})

	// TestAtlasRollsPages forces shelves and pages to fill, then falls back.
	t.Run("AtlasRollsPages", func(t *testing.T) {
		a := NewGlyphAtlas(8)

		a.MaxPages = 2

		added := 0

		for i := range 64 {
			k := GlyphKey{Family: "Inter", Size: 10, R: rune('a' + i%26), Phase: i}
			e, ok := a.Add(k, maskOf(3, 3, byte(i)), 3, 3)

			if !ok {
				continue
			}

			require.Less(t, e.Page, 2)
			require.LessOrEqual(t, e.X+e.W, a.Size)
			require.LessOrEqual(t, e.Y+e.H, a.Size)

			added++
		}

		require.Equal(t, 8, added, "two glyphs per shelf, two shelves per page")

		_, ok := a.Add(GlyphKey{Family: "Inter", Size: 10, R: 'z', Phase: 99}, maskOf(3, 3, 1), 3, 3)
		require.False(t, ok, "a full atlas falls back instead of growing without bound")

		// a glyph larger than a page can never be packed
		_, ok = a.Add(GlyphKey{Family: "Inter", Size: 40, R: 'Q'}, maskOf(9, 9, 1), 9, 9)
		require.False(t, ok)
	})

	t.Run("GlyphAtlasSizeArithmeticCannotOverflow", func(t *testing.T) {
		a := NewGlyphAtlas(math.MaxInt)
		require.Equal(t, DefaultAtlasSize, a.Size)
		require.NotPanics(t, func() {
			_, ok := a.Add(GlyphKey{}, nil, math.MaxInt, math.MaxInt)
			require.False(t, ok)

			_, ok = a.Add(GlyphKey{R: 1}, make([]byte, 4), 2, 2)
			require.True(t, ok)
		})

		a.Size = math.MaxInt // a corrupted atlas still fails closed

		_, ok := a.Add(GlyphKey{R: 2}, make([]byte, 4), 2, 2)
		require.False(t, ok)

		_, ok = newAtlasPage(math.MaxInt)
		require.False(t, ok)
	})

	t.Run("PageBudget", func(t *testing.T) {
		a := NewGlyphAtlas(256)

		mask := maskOf(256, 256, 255)
		for i := range 9 {
			e, ok := a.Add(GlyphKey{R: rune(i)}, mask, 256, 256)
			require.True(t, ok)
			require.Equal(t, i, e.Page)
		}

		require.Equal(t, 2, NewGlyphAtlas(1024).MaxPages)
		require.Equal(t, 1, NewGlyphAtlas(2048).MaxPages)
	})
}

// TestGlyphAtlas_Reset drops every entry and page on a font generation change.
func TestGlyphAtlas_Reset(t *testing.T) {
	a := NewGlyphAtlas(16)
	k := GlyphKey{Family: "Inter", Size: 12, R: 'A'}
	_, ok := a.Add(k, maskOf(2, 2, 255), 2, 2)
	require.True(t, ok)
	require.Len(t, a.Pages, 1)

	a.Reset()
	require.Zero(t, a.Len())
	require.Empty(t, a.Pages)

	_, ok = a.Lookup(k)
	require.False(t, ok)
}

func maskOf(w, h int, v byte) []byte {
	m := make([]byte, w*h)
	for i := range m {
		m[i] = v
	}

	return m
}

func mustLookup(t *testing.T, a *GlyphAtlas, k GlyphKey) AtlasEntry {
	t.Helper()

	e, ok := a.Lookup(k)
	require.True(t, ok)

	return e
}
