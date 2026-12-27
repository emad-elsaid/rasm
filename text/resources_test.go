// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the text engine.

package text

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func mustPrepare(t *testing.T, fonts *Resources, text string, size float32) *Run {
	t.Helper()

	run, _ := fonts.PrepareText("", 0, size, text)
	require.NotNil(t, run, "prepare %q", text)

	return run
}

func mustFontBytes(t *testing.T) []byte {
	t.Helper()

	data, err := DefaultFont()
	require.NoError(t, err)

	return data
}

func TestResources_LayoutFragment(t *testing.T) {
	fonts := fontsIn(t.TempDir())
	line := fonts.Layout("", FontRTL, 24, "ببب")

	for i := range 3 {
		part := fonts.LayoutFragment("", FontRTL, 24, "ببب", 2*i, 2*i+2)
		at := 0

		for _, g := range line.layout {
			if g.shape.cluster != i {
				continue
			}

			require.Less(t, at, len(part.layout))
			require.Equal(t, g.shape.id, part.layout[at].shape.id)
			require.Zero(t, part.layout[at].shape.cluster)

			at++
		}

		require.Len(t, part.layout, at)
	}
}

func TestNewResources(t *testing.T) {
	first, second := NewResources(), NewResources()
	run, width := first.PrepareText("Inter", 0, 16, "Width")
	require.NotNil(t, run)

	other, _ := second.PrepareText("Inter", 0, 16, "Width")
	require.NotSame(t, run, other)

	gen := first.TextGeneration()

	require.NoError(t, second.AddFont("Inter", 0, goregular.TTF))

	registered, advance := second.PrepareText("Inter", 0, 16, "Width")
	require.NotNil(t, registered)
	require.NotEqual(t, width, advance)

	measured, ok := second.MeasureText("Inter", 0, 16, "Width")
	require.True(t, ok)
	require.InDelta(t, advance, measured, 0)

	second.SetTextCacheBudgets(0, 0)
	second.RescanFonts()
	require.Same(t, gen, first.TextGeneration())

	cached, _ := first.PrepareText("Inter", 0, 16, "Width")
	require.Same(t, run, cached)
	require.NotEmpty(t, cached.Glyphs())
}

func TestResources_AddFont(t *testing.T) {
	fonts := NewResources()

	t.Run("FaceListSynthIsPerFace", func(t *testing.T) {
		// a bold request: the regular primary is synthesized, the registered bold
		// fallback is real (each face its own slot style)
		require.NoError(t, fonts.AddFont("mixplain", 0, mustFontBytes(t)))
		require.NoError(t, fonts.AddFont("mixbold", FontBold, mustFontBytes(t)))

		s := fonts.openSlot("mixplain, mixbold", FontBold, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.primary.synth&FontBold)
		require.Greater(t, s.primary.embolden, float32(0))
		require.Len(t, s.fallbacks, 1)
		require.Zero(t, s.fallbacks[0].synth&FontBold)
		require.Zero(t, s.fallbacks[0].embolden)

		// the same registered fallback requested regular needs no synthesis
		s = fonts.openSlot("mixplain, mixbold", 0, 16)
		require.NotNil(t, s)
		require.Zero(t, s.primary.synth)
		require.Zero(t, s.fallbacks[0].synth)
	})

	t.Run("AddFontWinsOverSystemIndex", func(t *testing.T) {
		dir := t.TempDir()
		writeFont(t, dir, "srgnf.ttf", renamedFont(t, "SrgnF"))

		tr := fontsIn(dir)
		require.True(t, fontNamedPathIs(tr, "SrgnF", filepath.Join(dir, "srgnf.ttf")))

		require.NoError(t, tr.AddFont("SrgnF", 0, mustFontBytes(t)))

		list := tr.resolveFonts("SrgnF", 0)
		require.Len(t, list, 1)
		require.NotNil(t, list[0].reg, "AddFont wins over the installed family")
		require.Equal(t, "SrgnF", list[0].family)
	})

	t.Run("AddFont", func(t *testing.T) {
		require.NoError(t, fonts.AddFont("test-bold", FontBold, mustFontBytes(t)))
		require.ErrorIs(t, fonts.AddFont("test-bad", 0, []byte{1, 2, 3}), ErrBadFont) // not a font

		// a face registered bold is picked for the style, un-synthesized
		run, width := fonts.PrepareText("test-bold", FontBold, 16, "Hi")
		require.NotNil(t, run)
		require.Greater(t, width, float32(0))
		require.Equal(t, 0, run.font.synth&FontBold)
	})

	t.Run("SameFamilyStyleResolution", func(t *testing.T) {
		// A registered bold face takes priority over synthetic bold.
		require.NoError(t, fonts.AddFont("duo", 0, mustFontBytes(t)))
		require.NoError(t, fonts.AddFont("duo", FontBold, mustFontBytes(t)))

		s := fonts.fontGet("duo", FontBold, 16)
		require.NotNil(t, s)
		require.Zero(t, s.synth&FontBold)

		s = fonts.fontGet("duo", 0, 16)
		require.NotNil(t, s)
	})

	t.Run("QuotedFamilyList", func(t *testing.T) {
		// Strip quotes around CSS family names.
		require.NoError(t, fonts.AddFont("quoted-face", 0, mustFontBytes(t)))

		run, _ := fonts.PrepareText(`'quoted-face', serif`, 0, 16, "Hi")
		require.NotNil(t, run)
	})

	t.Run("AddFontFlushesSlots", func(t *testing.T) {
		inter, err := DefaultFont()
		require.NoError(t, err)

		// resolve the fallback first
		_, _ = fonts.MeasureText("", 0, 19, "x")

		slotCount := func() int {
			fonts.mu.RLock()
			defer fonts.mu.RUnlock()

			return len(fonts.slots.items)
		}
		require.Positive(t, slotCount())
		require.NoError(t, fonts.AddFont("late-face", 0, inter))
		require.Zero(t, slotCount(), "a new face invalidates resolved slots")
		require.Empty(t, fonts.runs.items, "a new face invalidates runs")
	})

	t.Run("AddFontCopiesItsData", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		buf := append([]byte(nil), data...)
		require.NoError(t, fonts.AddFont("copytest", 0, buf))

		for i := range buf {
			buf[i] = 0 // the caller reuses its buffer
		}

		run, width := fonts.PrepareText("copytest", 0, 16, "Hi")
		require.NotNil(t, run, "the registered face survives the caller's buffer")
		require.Greater(t, width, float32(0))
	})
}

func TestResources_FontGet(t *testing.T) {
	fonts := NewResources()

	t.Run("SyntheticBoldSmears", func(t *testing.T) {
		// the default face has no bold: the slot synthesizes it
		s := fonts.fontGet("", FontBold, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.synth&FontBold)
		require.Greater(t, s.embolden, float32(0))

		plain, _ := fonts.PrepareText("", 0, 16, "bold")
		bold, _ := fonts.PrepareText("", FontBold, 16, "bold")

		require.NotNil(t, plain)
		require.NotNil(t, bold)

		// smeared bold covers at least as many pixels as the plain face
		sum := func(run *Run) int {
			n := 0
			for _, c := range run.mask {
				n += int(c)
			}

			return n
		}
		require.Greater(t, sum(bold), sum(plain))
	})

	t.Run("SyntheticItalicShears", func(t *testing.T) {
		s := fonts.fontGet("", FontItalic, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.synth&FontItalic)

		// the same text, sheared vs not: the shear moves the upper half
		// right of the unsheared upper half (letter shapes cancel out)
		plain, _ := fonts.PrepareText("", 0, 16, "Kg")
		ital, _ := fonts.PrepareText("", FontItalic, 16, "Kg")

		require.NotNil(t, plain)
		require.NotNil(t, ital)

		upper := func(run *Run) float64 {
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
	})
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

func TestResources_ResolveFonts(t *testing.T) {
	fonts := NewResources()

	t.Run("ResolveFontsSystemFamily", func(t *testing.T) {
		dir := t.TempDir()
		writeFont(t, dir, "synth.ttf", renamedFont(t, "Synth"))

		tr := fontsIn(dir)

		list := tr.resolveFonts("Synth", 0)
		require.Len(t, list, 1)
		require.Nil(t, list[0].reg, "a system face, not a registered one")
		require.Equal(t, filepath.Join(dir, "synth.ttf"), list[0].path)

		s := tr.openSlot("Synth", 0, 16)
		require.NotNil(t, s)
		require.Equal(t, filepath.Join(dir, "synth.ttf"), s.primary.path)

		w, ok := tr.MeasureText("Synth", 0, 16, "Hi")
		require.True(t, ok)
		require.Greater(t, w, float32(0))

		// a CSS list: the system face is the primary, the rest are fallbacks
		list = tr.resolveFonts("Synth, serif", 0)
		require.Len(t, list, 2)
		require.NotNil(t, list[1].reg, "the keyword family is the embedded Inter")
	})

	t.Run("GenericAndProbedFamilyFiles", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		serif := writeFont(t, dir, "DejaVuSerif.ttf", data)
		probe := writeFont(t, dir, "MyFont.ttf", data)
		tr := fontsIn(dir)

		t.Setenv("RASM_FONT", "")
		tr.flushFontCaches()

		require.Equal(t, serif, tr.resolveFonts("serif", 0)[0].path, "g_families serif")
		require.Equal(t, probe, tr.resolveFonts("MyFont", 0)[0].path, "<Family>.ttf probe")
	})

	t.Run("FontListResolvesFallbacks", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("FallbackFace", 0, data))

		list := fonts.resolveFonts("Inter, FallbackFace", 0)
		require.Len(t, list, 2, "the list resolves to primary + fallback")
		require.Equal(t, "FallbackFace", list[1].family)

		slot := fonts.openSlot("Inter, FallbackFace", 0, 16)
		require.NotNil(t, slot)
		require.Len(t, slot.fallbacks, 1)
		require.Same(t, slot.primary, slot.pick('A', nil, false), "the primary has ASCII")
		// a rune both faces lack still uses the primary's .notdef
		require.Same(t, slot.primary, slot.pick(0x10FFFD, nil, false))

		run, width := fonts.PrepareText("Inter, FallbackFace", 0, 16, "Hello")
		require.NotNil(t, run)
		require.Greater(t, width, float32(0))
	})
}

func TestResources_OpenSlot(t *testing.T) {
	fonts := NewResources()

	t.Run("NinthFallbackBeyondLongPrefix", func(t *testing.T) {
		names := make([]string, 10)
		for i := range 9 {
			names[i] = strings.Repeat("prefix", 6) + strconv.Itoa(i)
			require.NoError(t, fonts.AddFont(names[i], 0, goregular.TTF))
		}

		names[9] = "last-inter"
		require.NoError(t, fonts.AddFont(names[9], 0, mustFontBytes(t)))

		s := fonts.openSlot(strings.Join(names, ","), 0, 16)
		require.Len(t, s.fallbacks, 9)

		for r := rune(0x100); r < 0xffff; r++ {
			if !hasGlyph(s.primary, r) && hasGlyph(s.fallbacks[8], r) {
				require.Same(t, s.fallbacks[8], s.pick(r, nil, false))

				return
			}
		}

		t.Fatal("expected Inter to cover a rune missing from Go Regular")
	})

	t.Run("LargeMasksAndAdvance", func(t *testing.T) {
		small := mustPrepare(t, fonts, "A", 512)
		large := mustPrepare(t, fonts, "A", 1024)
		require.InDelta(t, 2*small.advance, large.advance, 1)
		require.Greater(t, large.mh, small.mh)
		require.Len(t, large.Glyphs(), 1)

		run, width := fonts.PrepareText("", 0, 1024, strings.Repeat("W", 40000))
		require.Nil(t, run)
		require.Greater(t, width, float32(1<<25))
	})

	t.Run("SystemFaceStyleFromOS2", func(t *testing.T) {
		dir := t.TempDir()
		bold := renamedFont(t, "Style")
		patchWeight(t, bold, 700)
		writeFont(t, dir, "style.ttf", bold)

		italic := renamedFont(t, "Style")
		patchItalic(t, italic)
		writeFont(t, dir, "style-i.ttf", italic)

		tr := fontsIn(dir)

		s := tr.openSlot("Style", FontBold, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.primary.have&FontBold, "the OS/2 weight is the face's own bold")
		require.Zero(t, s.primary.synth&FontBold)
		require.Zero(t, s.primary.embolden)

		// a bold face asked italic: only the italic is synthesized
		s = tr.openSlot("Style", FontBold|FontItalic, 16)
		require.NotNil(t, s)
		require.Equal(t, FontItalic, s.primary.synth)
	})

	t.Run("OpenSlotSkipsUnloadableSource", func(t *testing.T) {
		// a stale index entry (the file went away) gives way to the next entry
		src := &fontSource{path: filepath.Join(t.TempDir(), "goney.ttf")}
		require.Nil(t, fonts.sourceFace(src, 16, 0))

		// Use the default face if the entire list fails to load.
		dir := t.TempDir()
		path := writeFont(t, dir, "goney.ttf", renamedFont(t, "Goney"))
		tr := fontsIn(dir)
		require.True(t, fontNamedPathIs(tr, "Goney", path))

		require.NoError(t, os.Remove(path))

		s := tr.openSlot("Goney", 0, 16)
		require.NotNil(t, s)
		require.Empty(t, s.primary.path, "the embedded Inter draws it")

		w, ok := tr.MeasureText("Goney", 0, 16, "Hi")
		require.True(t, ok)
		require.Greater(t, w, float32(0))
	})
}

func TestResources_SourceFace(t *testing.T) {
	fonts := NewResources()

	t.Run("UncachedBacking", func(t *testing.T) {
		dir := t.TempDir()
		tr := fontsIn(dir)

		data := renamedFont(t, "Large")
		writeFont(t, dir, "seguiemj.ttf", data)

		tr.fontData.budget = int64(len(data))

		for _, size := range []float32{16, 24, 32} {
			run, _ := tr.PrepareText("Large", 0, size, "A")
			require.NotNil(t, run)
			require.NotEmpty(t, run.font.primary.path)
		}

		require.Empty(t, tr.fontData.items)
		require.Empty(t, tr.parsedFonts.items)
		require.Empty(t, tr.faces.items)
		require.Empty(t, tr.slots.items)
		require.Empty(t, tr.runs.items)

		slot := tr.openSlot("Inter, Large", 0, 16)
		require.Len(t, slot.fallbacks, 1)
		require.Empty(t, tr.slots.items)

		run := runGet(tr.openSlot("Inter", 0, 16), "A\uFE0FB\uFE0F")
		require.NotEmpty(t, run.layout[0].face.path)
		require.Same(t, run.layout[0].face, run.layout[1].face)
		require.Empty(t, tr.runs.items)
	})

	t.Run("BackingEviction", func(t *testing.T) {
		dir := t.TempDir()
		tr := fontsIn(dir)

		data := renamedFont(t, "First")
		path := writeFont(t, dir, "first.ttf", data)
		other := writeFont(t, dir, "other.ttf", data)

		tr.fontData.budget = int64(len(data)) + 4096

		run, _ := tr.PrepareText("First", 0, 16, "A")
		require.NotNil(t, run)
		require.Equal(t, path, run.font.primary.path)
		require.Same(t, run, runGet(run.font, "A"))
		require.NotEmpty(t, tr.fontPathData(other))
		require.Empty(t, tr.parsedFonts.items)

		require.Empty(t, tr.faces.items)
		require.Empty(t, tr.slots.items)
		require.Empty(t, tr.runs.items)
		require.NotEmpty(t, tr.fontPathData(path))
		require.NotNil(t, runGet(run.font, "B"))
		require.Empty(t, tr.runs.items)
	})

	t.Run("PerFaceEmboldenAdvance", func(t *testing.T) {
		src := &fontSource{reg: newRegistered("s", 0, mustFontBytes(t))}
		plain := fonts.sourceFace(src, 16, 0)
		bold := fonts.sourceFace(src, 16, FontBold)

		require.NotNil(t, plain)
		require.NotNil(t, bold)

		s := &fontSlot{px: 16, primary: plain}
		plainWidth := measureRun(s, "Hi")

		s.primary = bold

		boldWidth := measureRun(s, "Hi")
		require.Greater(t, boldWidth, plainWidth, "the glyph's own face adds the embolden")
	})

	t.Run("FaceCacheCachesPerFileAndSize", func(t *testing.T) {
		dir := t.TempDir()
		path := writeFont(t, dir, "cache.ttf", renamedFont(t, "Cache"))
		tr := fontsIn(dir)

		src := &fontSource{path: path}

		f16 := tr.sourceFace(src, 16, 0)
		require.NotNil(t, f16)
		require.Same(t, f16, tr.sourceFace(src, 16, 0), "same (file, index, style, px) reuses the face")
		require.NotSame(t, f16, tr.sourceFace(src, 20, 0), "another size is another face")

		// the parsed font stays cached: a later slot at a new size doesn't reread
		require.NoError(t, os.Remove(path))
		require.NotNil(t, tr.sourceFace(src, 24, 0))
	})
}

func TestResources_InterFont(t *testing.T) {
	tr := fontsIn(t.TempDir())

	for _, family := range []string{"", " ", ",", " , , ", "Nope, , Inter"} {
		list := tr.resolveFonts(family, 0)
		require.Len(t, list, 1, "%q resolves to one face", family)
		require.Same(t, tr.interFont(), list[0].reg, "%q is the embedded Inter", family)
	}
}

func TestDefaultFont(t *testing.T) {
	fonts := NewResources()

	t.Run("RenderersShareFontStorage", func(t *testing.T) {
		other := NewResources()
		require.Same(t, &fonts.interFont().src[0], &other.interFont().src[0])
	})

	t.Run("CallerOwned", func(t *testing.T) {
		first, err := DefaultFont()
		require.NoError(t, err)

		original := first[0]

		first[0] ^= 0xff

		second, err := DefaultFont()
		require.NoError(t, err)
		require.Equal(t, original, second[0])
		require.Equal(t, original, fonts.interFont().src[0])
	})

	t.Run("RasmFontOverridesDefaultFace", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		path := writeFont(t, dir, "custom.ttf", data)
		tr := fontsIn(dir)

		t.Setenv("RASM_FONT", path)
		tr.flushFontCaches()

		list := tr.resolveFonts("", 0)
		require.Len(t, list, 1, "RASM_FONT is the default face")
		require.Equal(t, path, list[0].path)
		require.Equal(t, path, tr.resolveFonts("sans-serif", 0)[0].path)
		require.Equal(t, path, tr.resolveFonts("Inter", 0)[0].path)
		require.Equal(t, path, tr.resolveFonts("Arial", 0)[0].path, "an uninstalled fam-0 name")
		require.Empty(t, tr.resolveFonts("serif", 0)[0].path, "serif is not fam 0")

		bad := writeFont(t, dir, "bad.ttf", []byte("not a font"))
		t.Setenv("RASM_FONT", bad)
		tr.flushFontCaches()

		list = tr.resolveFonts("", 0)
		require.Empty(t, list[0].path, "an unloadable RASM_FONT falls back to Inter")
	})

	t.Run("ExplicitFontPathFamily", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		path := writeFont(t, dir, "explicit.ttf", data)
		tr := fontsIn(dir)

		t.Setenv("RASM_FONT", "")
		tr.flushFontCaches()

		list := tr.resolveFonts(path, 0)
		require.NotEmpty(t, list)
		require.Equal(t, path, list[0].path, "face_lookup step 2")
	})
}
