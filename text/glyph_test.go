// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.

package text

import (
	"image"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBlitGlyph(t *testing.T) {
	mask := image.NewAlpha(image.Rect(0, 0, 1, 1))

	mask.Pix[0] = 255

	dr := image.Rect(2, 1, 3, 2)

	plain := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(plain, mask, dr, 2, &fontFace{})
	require.Equal(t, byte(255), plain.Pix[1*plain.Stride+2])
	require.Zero(t, plain.Pix[1*plain.Stride+3])

	// synthetic bold smears right by the face's embolden
	bold := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(bold, mask, dr, 2, &fontFace{embolden: 2})

	for x := 2; x <= 4; x++ {
		require.Equal(t, byte(255), bold.Pix[1*bold.Stride+x], "x=%d", x)
	}

	require.Zero(t, bold.Pix[1*bold.Stride+5])

	// synthetic italic shears about the baseline; 5 rows above 0.2 is one
	// whole pixel
	italic := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(italic, mask, dr, 6, &fontFace{synth: FontItalic})
	require.Zero(t, italic.Pix[1*italic.Stride+2])
	require.Equal(t, byte(255), italic.Pix[1*italic.Stride+3])
}

func TestResources_TextVMetrics(t *testing.T) {
	fonts := NewResources()

	t.Run("TextVMetricsUseOS2Gap", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		path := writeFont(t, dir, "metrics.ttf", data)
		tr := fontsIn(dir)

		t.Setenv("RASM_FONT", "")
		tr.flushFontCaches()

		ta, td, tg, wa, wd, ok := os2Metrics(data, 0)
		require.True(t, ok)

		f := tr.openSlot(path, 0, 16).primary
		upem := float32(f.sfnt.UnitsPerEm())
		ascent, descent, gap, ok2 := tr.TextVMetrics(path, 0)
		require.True(t, ok2)

		a, d := ta, -td
		if wa > 0 || wd > 0 {
			a, d = wa, wd
		}

		require.InDelta(t, float32(a)/upem, ascent, 1e-6)
		require.InDelta(t, float32(d)/upem, descent, 1e-6)
		require.InDelta(t, float32(tg)/upem, gap, 1e-6, "OS/2 typo line gap")
	})

	t.Run("TextVMetrics", func(t *testing.T) {
		ascent, descent, gap, ok := fonts.TextVMetrics("", 0)
		require.True(t, ok)
		require.InDelta(t, 0.97, float64(ascent), 0.3)  // Inter's hhea ascent ~0.97 em
		require.InDelta(t, 0.26, float64(descent), 0.2) // ~0.26 em
		require.Less(t, float64(gap), 0.35)
		require.GreaterOrEqual(t, gap, float32(0))
		require.Greater(t, ascent+descent, float32(1.0)) // more than an em tall
	})
}

func TestResources_MeasureText(t *testing.T) {
	fonts := NewResources()

	t.Run("MeasurementOnly", func(t *testing.T) {
		fonts.flushFontCaches()

		for _, text := range []string{"AV", "a\tb", "漢字", "a\u200d\uFE0F", "🙂", "\xff"} {
			width, ok := fonts.MeasureText("", FontBold, 16, text)
			require.True(t, ok)

			s := fonts.openSlot("", FontBold, 16)
			_, cached := fonts.runs.get(layoutKey{runKey: runKey{s, text}})
			require.False(t, cached, "measurement must not retain a drawable run")

			_, drawn := fonts.PrepareText("", FontBold, 16, text)
			require.InDelta(t, drawn, width, 0)
		}
	})

	t.Run("MeasureText", func(t *testing.T) {
		w1, ok := fonts.MeasureText("", 0, 12, "i")
		require.True(t, ok)

		w3, ok := fonts.MeasureText("", 0, 12, "iii")
		require.True(t, ok)
		require.Greater(t, w3, w1) // three i's are wider than one

		// spaces advance too, but a lone space has nothing to draw
		ws, ok := fonts.MeasureText("", 0, 12, " ")
		require.True(t, ok)
		require.Greater(t, ws, float32(0))

		run, _ := fonts.PrepareText("", 0, 12, " ")
		require.Nil(t, run)

		// the empty string measures zero and succeeds
		w, ok := fonts.MeasureText("", 0, 12, "")
		require.True(t, ok)
		require.Zero(t, w)

		// size scales the advance
		w12, _ := fonts.MeasureText("", 0, 12, "hello")
		w24, _ := fonts.MeasureText("", 0, 24, "hello")
		require.InDelta(t, w24, w12*2, 2.0)
	})

	t.Run("SyntheticBoldWidensAdvance", func(t *testing.T) {
		// Synthetic bold widens each glyph advance.
		plain, _ := fonts.MeasureText("", 0, 16, "Hi")
		bold, ok := fonts.MeasureText("", FontBold, 16, "Hi")
		require.True(t, ok)
		require.Greater(t, bold, plain)
	})

	t.Run("WalkPrefilter", func(t *testing.T) {
		// tab draws as a space; joiners draw nothing and add no width
		tab, _ := fonts.MeasureText("", 0, 16, "\t")
		space, _ := fonts.MeasureText("", 0, 16, " ")
		require.InDelta(t, float64(tab), float64(space), 0.01)

		plain, _ := fonts.MeasureText("", 0, 16, "AV")
		joined, _ := fonts.MeasureText("", 0, 16, "AV\u200d")
		require.InDelta(t, float64(joined), float64(plain), 0.01)

		run, _ := fonts.PrepareText("", 0, 16, "A\u200dV")
		require.NotNil(t, run)
	})
}

func TestResources_PrepareText(t *testing.T) {
	fonts := NewResources()

	t.Run("RunMaskShape", func(t *testing.T) {
		run := mustPrepare(t, fonts, "Ag", 16)
		require.Positive(t, run.mw)
		require.Positive(t, run.mh)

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
	})
}

func TestBlurTextMask(t *testing.T) {
	mask := []byte{0, 0, 0, 0, 255, 0, 0, 0, 0}
	blurTextMask(mask, 3)
	require.Equal(t, []byte{16, 32, 16, 32, 64, 32, 16, 32, 16}, mask)
}

func TestRun_Glyphs(t *testing.T) {
	fonts := NewResources()

	t.Run("MasksSurviveScratchReuse", func(t *testing.T) {
		run := mustPrepare(t, fonts, "Hello", 16)
		mask, _, _, _, _, _ := run.Mask()
		glyphs := run.Glyphs()
		require.NotEmpty(t, glyphs)

		original := append([]byte(nil), mask...)
		first := append([]byte(nil), glyphs[0].Mask...)

		for size := 12; size < 60; size++ {
			mustPrepare(t, fonts, "Other text", float32(size)).Glyphs()
		}

		require.Equal(t, original, mask)
		require.Equal(t, first, glyphs[0].Mask)
	})

	// TestGlyphsReconstructMask checks the per-glyph masks compose back to
	// the whole-run coverage mask, so an atlas path stays pixel-faithful.
	t.Run("GlyphsReconstructMask", func(t *testing.T) {
		for _, tc := range []struct {
			text  string
			flags int
		}{
			{"Hello", 0},
			{"Ag j", 0},
			{"WAVE", 0},
			{"fi", 0},
			{"Hello World", int(TextSnap)},
			{"i j k", int(TextSnap) | FontItalic},
			{"السلام عليكم", int(TextSnap)},
			{"السَّلَامُ", 0},
			{"ملف 123 main.go", int(TextSnap)},
			{"پاکستان", int(TextSnap)},
		} {
			t.Run(tc.text, func(t *testing.T) {
				run, width := fonts.PrepareText("", tc.flags, 16, tc.text)
				require.NotNil(t, run)
				require.Positive(t, width)

				mask, w, h, _, _, ok := run.Mask()
				require.True(t, ok)

				glyphs := run.Glyphs()
				require.NotEmpty(t, glyphs, "every glyph has ink")
				require.False(t, glyphsOverlap(glyphs))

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

							v := min(uint16(got[i])+uint16(g.Mask[y*g.W+x]), 255)

							got[i] = byte(v)
						}
					}
				}

				require.Equal(t, mask, got)
				require.NotEmpty(t, phases)

				if tc.flags&int(TextSnap) != 0 {
					require.Equal(t, map[int]bool{0: true}, phases)
				}
			})
		}
	})

	// TestGlyphsOverlapFallback keeps runs whose glyph ink overlaps on the
	// whole-run mask: the atlas draws source-over quads, but the software run
	// mask adds coverage, so overlapping ink cannot be split.
	t.Run("GlyphsOverlapFallback", func(t *testing.T) {
		run, _ := fonts.PrepareText("", FontBold, 13, "ffi")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "overlapping ink falls back")
		require.Nil(t, run.Glyphs(), "the fallback is cached")

		run, _ = fonts.PrepareText("", FontBold|int(TextSnap), 10, "ffi")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "snapped glyphs still overlap")

		run, _ = fonts.PrepareText("", 0, 13, "Agy")
		require.NotNil(t, run)
		require.NotEmpty(t, run.Glyphs(), "separated ink keeps the atlas")

		// bold "T." has intersecting ink boxes with no shared ink pixel
		run, _ = fonts.PrepareText("", FontBold, 13, "T.")
		require.NotNil(t, run)
		require.NotEmpty(t, run.Glyphs(), "box intersection without shared ink keeps the atlas")
	})

	// TestGlyphsFallback marks the runs the atlas cannot split.
	t.Run("GlyphsFallback", func(t *testing.T) {
		run, _ := fonts.PrepareText("", 0, 14, "   ")
		if run != nil {
			require.Nil(t, run.Glyphs(), "whitespace has no glyph ink")
		}

		run, _ = fonts.PrepareText("", FontUnderline, 14, "under")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "the underline is a run-level stroke")

		run, _ = fonts.PrepareText("", int(TextSnap|TextLCD), 14, "Hello")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "LCD coverage needs a whole run")

		run, _ = fonts.PrepareText("", int(TextSnap), 16, strings.Repeat("A", 512))
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "long snapped runs bound scratch scanning")

		var empty *Run

		require.Nil(t, empty.Glyphs())

		ox, oy := empty.Origin()
		require.Zero(t, ox)
		require.Zero(t, oy)
	})
}
