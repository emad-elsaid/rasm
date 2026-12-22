// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.

package gpu

import (
	"math"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/math/fixed"
)

func TestRunGet(t *testing.T) {
	fonts := NewTextResources()

	t.Run("UncachedSlot", func(t *testing.T) {
		slot := *fonts.openSlot("", 0, 16)
		first := runGet(&slot, "abc")
		require.NotSame(t, first, runGet(&slot, "abc"))
	})

	tr := NewTextResources()

	tr.runs.budget = 1024

	s := tr.openSlot("", 0, 64)
	gen := tr.TextGeneration()
	first := runGet(s, "a")
	second := runGet(s, "b")
	require.Same(t, first, runGet(s, "a"))
	runGet(s, "c")

	require.Same(t, first, runGet(s, "a"))
	require.NotSame(t, second, runGet(s, "b"))

	large, _ := tr.PrepareText("", 0, 64, "a")
	require.NotNil(t, large)
	require.NotSame(t, large, runGet(s, "a"))
	tr.SetTextCacheBudgets(-1, 0)

	uncached := runGet(s, "a")
	require.NotSame(t, uncached, runGet(s, "a"))
	require.Same(t, gen, tr.TextGeneration())
}

func TestAsksEmoji(t *testing.T) {
	require.True(t, asksEmoji([]rune("A\uFE0F"), 0))
	require.False(t, asksEmoji([]rune("A"), 0))
	require.False(t, asksEmoji([]rune("\uFE0FB"), 0), "the lookahead is the next rune")
	require.True(t, asksEmoji([]rune("A\uFE0F\uFE0F"), 1))
	require.True(t, asksEmoji([]rune("AB\uFE0F"), 1))
	require.False(t, asksEmoji(nil, 0))
}

func TestUtf8Next(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   string
		want rune
		next int
	}{
		{"ascii", "A", 'A', 1},
		{"two bytes", "\xc3\xa9", 'é', 2},
		{"four bytes", "\xf0\x9f\x98\x80", 0x1F600, 4},
		{"truncated sequence is one replacement", "\xe4\xb8", 0xFFFD, 2},
		{"broken sequence consumes its lead", "\xe4A\x80", 0xFFFD, 1},
		{"bad lead byte", "\xff", 0xFFFD, 1},
		{"overlong decodes as its scalar", "\xc0\x80", 0, 2},
		{"surrogate decodes as its scalar", "\xed\xa0\x80", 0xD800, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, n := utf8Next(tt.in)
			require.Equal(t, tt.want, r)
			require.Equal(t, tt.next, n)
		})
	}

	runes := runRunes("A\xffB")
	require.Equal(t, []rune{'A', 0xFFFD, 'B'}, runes)
}

func TestKernAdvance(t *testing.T) {
	fonts := NewTextResources()

	t.Run("KerningUsesLegacyKernOnly", func(t *testing.T) {
		s := fonts.fontGet("", 0, 16)
		require.NotNil(t, s)
		require.False(t, s.primary.kern, "the embedded Inter has no kern table")
		require.Zero(t, kernAdvance(s.primary, 'A', 'V'), "no legacy kern table, no kerning")
	})

	t.Run("KernAdvanceScalesToPixels", func(t *testing.T) {
		path := ""

		for _, p := range []string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSansCondensed.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
			"/usr/share/fonts/liberation/LiberationSans-Regular.ttf",
		} {
			if _, err := os.Stat(p); err == nil {
				path = p

				break
			}
		}

		if path == "" {
			t.Skip("no legacy-kern font installed")
		}

		src := &fontSource{path: path}
		require.NotNil(t, fonts.sourceFont(src))

		f := fonts.sourceFace(src, 13, 0)
		require.NotNil(t, f)
		require.True(t, f.kern)

		raw := f.face.Kern('T', 'o') // font units (upem passed as ppem)
		if raw == 0 {
			t.Skip("no kern pair")
		}

		upem := float64(f.sfnt.UnitsPerEm())
		want := fixed.Int26_6(math.Round(float64(raw) * float64(f.ppem) / upem))
		got := kernAdvance(f, 'T', 'o')
		require.Equal(t, want, got)
		require.NotEqual(t, raw, got, "the value is in pixels")
		require.Greater(t, absInt(int(got)), 1, "a real kern pair is not rounded away")
	})
}
