// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.

package gpu

import (
	"image"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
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

func TestTextResources_TextVMetrics(t *testing.T) {
	fonts := NewTextResources()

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

func TestRaster_DrawTextRun(t *testing.T) {
	fonts := NewTextResources()
	require.NoError(t, fonts.AddFont("", 0, goregular.TTF))

	const mode = int(TextSnap | TextLCD)

	run, width := fonts.PrepareText("", mode, 15, "library")
	require.NotEmpty(t, run.LCDMask())

	gray, grayWidth := fonts.PrepareText("", int(TextSnap), 15, "library")
	require.InDelta(t, width, grayWidth, 0)
	require.Empty(t, gray.LCDMask())

	target := NewRaster(110, 28)

	src := NewRaster(110, 28)
	src.AttachSink(NewSoftwareBackend(target).Sink())
	src.SetFont("", FontItalic)

	ink := [4]float32{1, 1, 1, 1}
	src.DrawTextRun(2, 20, run, ink)

	ref := NewRaster(110, 28)
	ref.DrawTextRun(2, 20, run, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
	require.Equal(t, FontItalic, target.fontFlags)
	require.Same(t, src.TextResources(), target.TextResources())

	for _, r := range []*Raster{src, ref} {
		r.SetAlpha(true)
		r.Clear(0, 0, 110, 28)
	}

	src.DrawTextRun(2, 20, run, ink)
	ref.DrawTextRun(2, 20, gray, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
}

func TestTextResources_MeasureText(t *testing.T) {
	fonts := NewTextResources()

	t.Run("MeasurementOnly", func(t *testing.T) {
		fonts.flushFontCaches()

		for _, text := range []string{"AV", "a\tb", "漢字", "a\u200d\uFE0F", "🙂", "\xff"} {
			width, ok := fonts.MeasureText("", FontBold, 16, text)
			require.True(t, ok)

			s := fonts.openSlot("", FontBold, 16)
			_, cached := fonts.runs.get(runKey{s, text})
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

func TestRaster_MeasureText(t *testing.T) {
	r := NewRaster(1, 1)
	calls := 0

	r.AttachSink(&FuncSink{MeasureTextFunc: func(family string, flags int, size float32, text string) (float32, bool) {
		calls++

		require.Equal(t, "browser-font", family)
		require.Equal(t, FontBold, flags)
		require.InDelta(t, float32(18), size, 0)

		return float32(len(text)) * 7, true
	}})

	width, ok := r.MeasureText("browser-font", FontBold, 18, "long text")
	require.True(t, ok)
	require.InDelta(t, float32(63), width, 0)
	require.Equal(t, 1, calls)
}

func TestTextResources_PrepareText(t *testing.T) {
	fonts := NewTextResources()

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

	t.Run("MissingGlyphAdvancesAndDrawsTofu", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("tofu-test", 0, data))

		w, ok := fonts.MeasureText("tofu-test", 0, 16, "中")
		require.True(t, ok)
		require.Greater(t, w, float32(0), "the .notdef advance is used")

		we, _ := fonts.MeasureText("tofu-test", 0, 16, "")
		require.Greater(t, w, we, "an empty string is zero wide")

		r := NewRaster(40, 24)
		r.SetTextResources(fonts)
		r.SetFont("tofu-test", 0)
		r.BeginFrame(40, 24)
		r.DrawText(4, 16, "中", 16, [4]float32{1, 1, 1, 1})
		require.NoError(t, r.EndFrame())

		ink := 0

		for _, p := range r.Pixels() {
			if p&0x00FFFFFF != 0 {
				ink++
			}
		}

		require.Positive(t, ink, "the tofu box draws")
	})
}

func TestRaster_DrawText(t *testing.T) {
	fonts := NewTextResources()

	t.Run("DrawTextPixels", func(t *testing.T) {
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
		run1, _ := fonts.PrepareText("", 0, 14, "Hello")
		run2, _ := fonts.PrepareText("", 0, 14, "Hello")
		require.Equal(t, run1, run2)

		// the generation is stable until fonts change
		gen := fonts.TextGeneration()

		require.NoError(t, fonts.AddFont("test-face", FontBold, mustFontBytes(t)))
		require.NotSame(t, gen, fonts.TextGeneration())
	})

	t.Run("TextClipAndAlpha", func(t *testing.T) {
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
	})
}

func TestBlurTextMask(t *testing.T) {
	mask := []byte{0, 0, 0, 0, 255, 0, 0, 0, 0}
	blurTextMask(mask, 3)
	require.Equal(t, []byte{16, 32, 16, 32, 64, 32, 16, 32, 16}, mask)
}

func TestTextRun_Glyphs(t *testing.T) {
	fonts := NewTextResources()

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

	// TestTextGlyphsReconstructMask checks the per-glyph masks compose back to
	// the whole-run coverage mask, so an atlas path stays pixel-faithful.
	t.Run("TextGlyphsReconstructMask", func(t *testing.T) {
		for _, text := range []string{"Hello", "Ag j", "WAVE", "fi"} {
			t.Run(text, func(t *testing.T) {
				run, width := fonts.PrepareText("", 0, 16, text)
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

							v := min(uint16(got[i])+uint16(g.Mask[y*g.W+x]), 255)

							got[i] = byte(v)
						}
					}
				}

				require.Equal(t, mask, got)
				require.NotEmpty(t, phases)
			})
		}
	})

	// TestTextGlyphsOverlapFallback keeps runs whose glyph ink overlaps on the
	// whole-run mask: the atlas draws source-over quads, but the software run
	// mask adds coverage, so overlapping ink cannot be split.
	t.Run("TextGlyphsOverlapFallback", func(t *testing.T) {
		run, _ := fonts.PrepareText("", FontBold, 13, "ffi")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "overlapping ink falls back")
		require.Nil(t, run.Glyphs(), "the fallback is cached")

		run, _ = fonts.PrepareText("", 0, 13, "Agy")
		require.NotNil(t, run)
		require.NotEmpty(t, run.Glyphs(), "separated ink keeps the atlas")

		// bold "T." has intersecting ink boxes with no shared ink pixel
		run, _ = fonts.PrepareText("", FontBold, 13, "T.")
		require.NotNil(t, run)
		require.NotEmpty(t, run.Glyphs(), "box intersection without shared ink keeps the atlas")
	})

	// TestTextGlyphsFallback marks the runs the atlas cannot split.
	t.Run("TextGlyphsFallback", func(t *testing.T) {
		run, _ := fonts.PrepareText("", 0, 14, "   ")
		if run != nil {
			require.Nil(t, run.Glyphs(), "whitespace has no glyph ink")
		}

		run, _ = fonts.PrepareText("", FontUnderline, 14, "under")
		require.NotNil(t, run)
		require.Nil(t, run.Glyphs(), "the underline is a run-level stroke")

		var empty *TextRun

		require.Nil(t, empty.Glyphs())

		ox, oy := empty.Origin()
		require.Zero(t, ox)
		require.Zero(t, oy)
	})
}
