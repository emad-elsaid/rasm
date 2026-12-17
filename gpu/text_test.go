// Tests for the text engine.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"math"
	"os"
	"testing"

	"golang.org/x/image/math/fixed"

	"github.com/stretchr/testify/require"
)

func mustPrepare(t *testing.T, text string, size float32) *TextRun {
	t.Helper()
	run, _ := PrepareText("", 0, size, text)
	require.NotNil(t, run, "prepare %q", text)

	return run
}

func TestMeasureText(t *testing.T) {
	w1, ok := MeasureText("", 0, 12, "i")
	require.True(t, ok)
	w3, ok := MeasureText("", 0, 12, "iii")
	require.True(t, ok)
	require.Greater(t, w3, w1) // three i's are wider than one

	// spaces advance too, but a lone space has nothing to draw
	ws, ok := MeasureText("", 0, 12, " ")
	require.True(t, ok)
	require.Greater(t, ws, float32(0))
	run, _ := PrepareText("", 0, 12, " ")
	require.Nil(t, run)

	// the empty string measures zero and succeeds
	w, ok := MeasureText("", 0, 12, "")
	require.True(t, ok)
	require.Zero(t, w)

	// size scales the advance
	w12, _ := MeasureText("", 0, 12, "hello")
	w24, _ := MeasureText("", 0, 24, "hello")
	require.InDelta(t, w24, w12*2, 2.0)
}

func TestRasterMeasureTextUsesSink(t *testing.T) {
	r := NewRaster(1, 1)
	calls := 0
	r.AttachSink(&FuncSink{MeasureTextFunc: func(family string, flags int, size float32, text string) (float32, bool) {
		calls++
		require.Equal(t, "browser-font", family)
		require.Equal(t, FontBold, flags)
		require.Equal(t, float32(18), size)

		return float32(len(text)) * 7, true
	}})

	width, ok := r.MeasureText("browser-font", FontBold, 18, "long text")
	require.True(t, ok)
	require.Equal(t, float32(63), width)
	require.Equal(t, 1, calls)
}

func TestRunMaskShape(t *testing.T) {
	run := mustPrepare(t, "Ag", 16)
	require.Greater(t, run.mw, 0)
	require.Greater(t, run.mh, 0)
	// the baseline is the ascent row, from the OS/2 Windows metrics
	s := run.font
	require.Equal(t, s.ascent, run.oy)

	// coverage exists and stays in range
	found := false

	for _, c := range run.mask {
		require.LessOrEqual(t, c, byte(255))
		if c != 0 {
			found = true
		}
	}
	require.True(t, found)

	// a glyph sits above the baseline: the 'A' has coverage there
	top := false

	for y := range run.oy {
		for x := range run.mw {
			if run.mask[y*run.mw+x] != 0 {
				top = true
			}
		}
	}
	require.True(t, top)
}

func TestDrawTextPixels(t *testing.T) {
	r := NewRaster(64, 24)
	ok := r.DrawText(4, 17, "Hello", 14, [4]float32{1, 1, 1, 1})
	require.True(t, ok)

	lit := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 20) // letters are visible

	// the run cache returns the same run for the same text
	run1, _ := PrepareText("", 0, 14, "Hello")
	run2, _ := PrepareText("", 0, 14, "Hello")
	require.Equal(t, run1, run2)

	// the generation is stable until fonts change
	gen := TextGeneration()
	require.NoError(t, AddFont("test-face", FontBold, mustFontBytes(t)))
	require.NotEqual(t, gen, TextGeneration())
}

func mustFontBytes(t *testing.T) []byte {
	t.Helper()
	data, err := DefaultFont()
	require.NoError(t, err)

	return data
}

func TestAddFont(t *testing.T) {
	require.NoError(t, AddFont("test-bold", FontBold, mustFontBytes(t)))
	require.ErrorIs(t, AddFont("test-bad", 0, []byte{1, 2, 3}), ErrBadFont) // not a font

	// a face registered bold is picked for the style, un-synthesized
	run, width := PrepareText("test-bold", FontBold, 16, "Hi")
	require.NotNil(t, run)
	require.Greater(t, width, float32(0))
	require.Equal(t, 0, run.font.synth&FontBold)
}

func TestSyntheticBoldSmears(t *testing.T) {
	// the default face has no bold: the slot synthesizes it
	s := fontGet("", FontBold, 16)
	require.NotNil(t, s)
	require.NotZero(t, s.synth&FontBold)
	require.Greater(t, s.embolden, float32(0))

	plain, _ := PrepareText("", 0, 16, "bold")
	bold, _ := PrepareText("", FontBold, 16, "bold")
	require.NotNil(t, plain)
	require.NotNil(t, bold)
	// smeared bold covers at least as many pixels as the plain face
	sum := func(run *TextRun) int {
		n := 0
		for _, c := range run.mask {
			n += int(c)
		}

		return n
	}
	require.Greater(t, sum(bold), sum(plain))
}

func TestSyntheticItalicShears(t *testing.T) {
	s := fontGet("", FontItalic, 16)
	require.NotNil(t, s)
	require.NotZero(t, s.synth&FontItalic)

	// the same text, sheared vs not: the shear moves the upper half
	// right of the unsheared upper half (letter shapes cancel out)
	plain, _ := PrepareText("", 0, 16, "Kg")
	ital, _ := PrepareText("", FontItalic, 16, "Kg")
	require.NotNil(t, plain)
	require.NotNil(t, ital)
	upper := func(run *TextRun) float64 {
		sum, wsum := 0.0, 0.0

		for y := range run.oy {
			for x := range run.mw {
				c := float64(run.mask[y*run.mw+x])
				sum += c * float64(x)
				wsum += c
			}
		}
		if wsum == 0 {
			return 0
		}

		return sum / wsum
	}
	require.Greater(t, upper(ital), upper(plain)+1.0)
}

func TestSyntheticBoldWidensAdvance(t *testing.T) {
	// glyph_walk adds the embolden per glyph: bold measures wider
	plain, _ := MeasureText("", 0, 16, "Hi")
	bold, ok := MeasureText("", FontBold, 16, "Hi")
	require.True(t, ok)
	require.Greater(t, bold, plain)
}

func TestWalkPrefilter(t *testing.T) {
	// tab draws as a space; joiners draw nothing and add no width
	tab, _ := MeasureText("", 0, 16, "\t")
	space, _ := MeasureText("", 0, 16, " ")
	require.InDelta(t, float64(tab), float64(space), 0.01)

	plain, _ := MeasureText("", 0, 16, "AV")
	joined, _ := MeasureText("", 0, 16, "AV\u200d")
	require.InDelta(t, float64(joined), float64(plain), 0.01)
	run, _ := PrepareText("", 0, 16, "A\u200dV")
	require.NotNil(t, run)
}

func TestSameFamilyStyleResolution(t *testing.T) {
	// a family registered in two styles: the bold request gets the
	// real bold face, un-synthesized (face_lookup's two passes)
	require.NoError(t, AddFont("duo", 0, mustFontBytes(t)))
	require.NoError(t, AddFont("duo", FontBold, mustFontBytes(t)))
	s := fontGet("duo", FontBold, 16)
	require.NotNil(t, s)
	require.Zero(t, s.synth&FontBold)
	s = fontGet("duo", 0, 16)
	require.NotNil(t, s)
}

func TestQuotedFamilyList(t *testing.T) {
	// CSS-list entries may carry quotes; family_next trims them
	require.NoError(t, AddFont("quoted-face", 0, mustFontBytes(t)))
	run, _ := PrepareText(`'quoted-face', serif`, 0, 16, "Hi")
	require.NotNil(t, run)
}

func TestTextShadowCoverage(t *testing.T) {
	mask := []byte{0, 0, 0, 0, 255, 0, 0, 0, 0}
	blurTextMask(mask, 3)
	require.Equal(t, []byte{16, 32, 16, 32, 64, 32, 16, 32, 16}, mask)
}

func TestTextVMetrics(t *testing.T) {
	ascent, descent, gap, ok := TextVMetrics("", 0)
	require.True(t, ok)
	require.InDelta(t, float64(ascent), 0.97, 0.3)  // Inter's hhea ascent ~0.97 em
	require.InDelta(t, float64(descent), 0.26, 0.2) // ~0.26 em
	require.Less(t, float64(gap), 0.35)
	require.GreaterOrEqual(t, gap, float32(0))
	require.Greater(t, ascent+descent, float32(1.0)) // more than an em tall
}

func TestTextClipAndAlpha(t *testing.T) {
	r := NewRaster(32, 16)
	// drawn at the right edge: clipped without panic
	require.True(t, r.DrawText(24, 12, "Clipped text", 12, [4]float32{1, 1, 1, 1}))

	// half-alpha text blends, not replaces
	r = NewRaster(32, 16)
	r.FillRect(0, 0, 32, 16, [4]float32{0, 0, 0, 1})
	r.DrawText(4, 12, "A", 12, [4]float32{1, 1, 1, 0.5})
	found := false

	for _, p := range r.Pixels() {
		if p != 0 {
			found = true
		}
	}
	require.True(t, found)
}

func TestMissingGlyphAdvancesAndDrawsTofu(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	require.NoError(t, AddFont("tofu-test", 0, data))
	w, ok := MeasureText("tofu-test", 0, 16, "中")
	require.True(t, ok)
	require.Greater(t, w, float32(0), "the .notdef advance is used")
	we, _ := MeasureText("tofu-test", 0, 16, "")
	require.Greater(t, w, we, "an empty string is zero wide")

	r := NewRaster(40, 24)
	r.SetFont("tofu-test", 0)
	r.BeginFrame(40, 24)
	r.DrawText(4, 16, "中", 16, [4]float32{1, 1, 1, 1})
	r.EndFrame()
	ink := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			ink++
		}
	}
	require.Greater(t, ink, 0, "the tofu box draws")
}

func TestAddFontFlushesSlots(t *testing.T) {
	inter, err := DefaultFont()
	require.NoError(t, err)
	// resolve the fallback first
	_, _ = MeasureText("", 0, 19, "x")
	require.NotEmpty(t, slotCount())
	require.NoError(t, AddFont("late-face", 0, inter))
	require.Zero(t, slotCount(), "a new face invalidates resolved slots")
	require.Empty(t, gRuns, "a new face invalidates runs")
}

func TestKerningUsesLegacyKernOnly(t *testing.T) {
	s := fontGet("", 0, 16)
	require.NotNil(t, s)
	require.False(t, s.primary.kern, "the embedded Inter has no kern table")
	require.Zero(t, kernAdvance(s.primary, 'A', 'V'), "no legacy kern table, no kerning")
}

func TestKernAdvanceScalesToPixels(t *testing.T) {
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
	require.NotNil(t, sourceFont(src))
	f := sourceFace(src, 13, 0)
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
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// TestTextGlyphsReconstructMask checks the per-glyph masks compose back to
// the whole-run coverage mask, so an atlas path stays pixel-faithful.
func TestTextGlyphsReconstructMask(t *testing.T) {
	for _, text := range []string{"Hello", "Ag j", "WAVE", "fi"} {
		t.Run(text, func(t *testing.T) {
			run, width := PrepareText("", 0, 16, text)
			require.NotNil(t, run)
			require.Positive(t, width)
			mask, w, h, _, _, ok := run.Mask()
			require.True(t, ok)
			glyphs := run.Glyphs()
			require.NotEmpty(t, glyphs, "every glyph has ink")

			got := make([]byte, w*h)
			phases := map[int]bool{}

			for _, g := range glyphs {
				require.Positive(t, g.W)
				require.Positive(t, g.H)

				phases[g.Phase] = true
				for y := range g.H {
					for x := range g.W {
						i := (g.Y+y)*w + g.X + x
						require.GreaterOrEqual(t, i, 0)
						v := min(int(got[i])+int(g.Mask[y*g.W+x]), 255)
						got[i] = byte(v)
					}
				}
			}
			require.Equal(t, mask, got)
			require.NotEmpty(t, phases)
		})
	}
}

// TestTextGlyphsOverlapFallback keeps runs whose glyph ink overlaps on the
// whole-run mask: the atlas draws source-over quads, but the software run
// mask adds coverage, so overlapping ink cannot be split.
func TestTextGlyphsOverlapFallback(t *testing.T) {
	run, _ := PrepareText("", FontBold, 13, "ffi")
	require.NotNil(t, run)
	require.Nil(t, run.Glyphs(), "overlapping ink falls back")
	require.Nil(t, run.Glyphs(), "the fallback is cached")

	run, _ = PrepareText("", 0, 13, "Agy")
	require.NotNil(t, run)
	require.NotEmpty(t, run.Glyphs(), "separated ink keeps the atlas")

	// bold "T." has intersecting ink boxes with no shared ink pixel
	run, _ = PrepareText("", FontBold, 13, "T.")
	require.NotNil(t, run)
	require.NotEmpty(t, run.Glyphs(), "box intersection without shared ink keeps the atlas")
}

// TestTextGlyphsFallback marks the runs the atlas cannot split.
func TestTextGlyphsFallback(t *testing.T) {
	run, _ := PrepareText("", 0, 14, "   ")
	if run != nil {
		require.Nil(t, run.Glyphs(), "whitespace has no glyph ink")
	}
	run, _ = PrepareText("", FontUnderline, 14, "under")
	require.NotNil(t, run)
	require.Nil(t, run.Glyphs(), "the underline is a run-level stroke")

	var empty *TextRun
	require.Nil(t, empty.Glyphs())
	ox, oy := empty.Origin()
	require.Zero(t, ox)
	require.Zero(t, oy)
}

func TestFontListResolvesFallbacks(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	require.NoError(t, AddFont("FallbackFace", 0, data))

	list := resolveFonts("Inter, FallbackFace", 0)
	require.Len(t, list, 2, "the list resolves to primary + fallback")
	require.Equal(t, "FallbackFace", list[1].family)

	slot := openSlot("Inter, FallbackFace", 0, 16)
	require.NotNil(t, slot)
	require.Len(t, slot.fallbacks, 1)
	require.Same(t, slot.primary, slot.faceFor('A'), "the primary has ASCII")
	// a rune both faces lack still uses the primary's .notdef
	require.Same(t, slot.primary, slot.faceFor(0x10FFFD))

	run, width := PrepareText("Inter, FallbackFace", 0, 16, "Hello")
	require.NotNil(t, run)
	require.Greater(t, width, float32(0))
}
