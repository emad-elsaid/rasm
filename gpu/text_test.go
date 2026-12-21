// Tests for the text engine.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func mustPrepare(t *testing.T, text string, size float32) *TextRun {
	t.Helper()

	run, _ := PrepareText("", 0, size, text)
	require.NotNil(t, run, "prepare %q", text)

	return run
}

func mustFontBytes(t *testing.T) []byte {
	t.Helper()

	data, err := DefaultFont()
	require.NoError(t, err)

	return data
}

func TestAddFont(t *testing.T) {
	t.Run("FaceListSynthIsPerFace", func(t *testing.T) {
		// a bold request: the regular primary is synthesized, the registered bold
		// fallback is real (each face its own slot style)
		require.NoError(t, AddFont("mixplain", 0, mustFontBytes(t)))
		require.NoError(t, AddFont("mixbold", FontBold, mustFontBytes(t)))

		s := openSlot("mixplain, mixbold", FontBold, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.primary.synth&FontBold)
		require.Greater(t, s.primary.embolden, float32(0))
		require.Len(t, s.fallbacks, 1)
		require.Zero(t, s.fallbacks[0].synth&FontBold)
		require.Zero(t, s.fallbacks[0].embolden)

		// the same registered fallback requested regular needs no synthesis
		s = openSlot("mixplain, mixbold", 0, 16)
		require.NotNil(t, s)
		require.Zero(t, s.primary.synth)
		require.Zero(t, s.fallbacks[0].synth)
	})

	t.Run("AddFontWinsOverSystemIndex", func(t *testing.T) {
		dir := t.TempDir()
		writeFont(t, dir, "srgnf.ttf", renamedFont(t, "SrgnF"))
		useFontDirs(t, dir)
		require.True(t, fontNamedPathIs(t, "SrgnF", filepath.Join(dir, "srgnf.ttf")))

		require.NoError(t, AddFont("SrgnF", 0, mustFontBytes(t)))

		list := resolveFonts("SrgnF", 0)
		require.Len(t, list, 1)
		require.NotNil(t, list[0].reg, "AddFont wins over the installed family")
		require.Equal(t, "SrgnF", list[0].family)
	})

	t.Run("AddFont", func(t *testing.T) {
		require.NoError(t, AddFont("test-bold", FontBold, mustFontBytes(t)))
		require.ErrorIs(t, AddFont("test-bad", 0, []byte{1, 2, 3}), ErrBadFont) // not a font

		// a face registered bold is picked for the style, un-synthesized
		run, width := PrepareText("test-bold", FontBold, 16, "Hi")
		require.NotNil(t, run)
		require.Greater(t, width, float32(0))
		require.Equal(t, 0, run.font.synth&FontBold)
	})

	t.Run("SameFamilyStyleResolution", func(t *testing.T) {
		// A registered bold face takes priority over synthetic bold.
		require.NoError(t, AddFont("duo", 0, mustFontBytes(t)))
		require.NoError(t, AddFont("duo", FontBold, mustFontBytes(t)))

		s := fontGet("duo", FontBold, 16)
		require.NotNil(t, s)
		require.Zero(t, s.synth&FontBold)

		s = fontGet("duo", 0, 16)
		require.NotNil(t, s)
	})

	t.Run("QuotedFamilyList", func(t *testing.T) {
		// Strip quotes around CSS family names.
		require.NoError(t, AddFont("quoted-face", 0, mustFontBytes(t)))

		run, _ := PrepareText(`'quoted-face', serif`, 0, 16, "Hi")
		require.NotNil(t, run)
	})

	t.Run("AddFontFlushesSlots", func(t *testing.T) {
		inter, err := DefaultFont()
		require.NoError(t, err)

		// resolve the fallback first
		_, _ = MeasureText("", 0, 19, "x")

		require.NotEmpty(t, slotCount())
		require.NoError(t, AddFont("late-face", 0, inter))
		require.Zero(t, slotCount(), "a new face invalidates resolved slots")
		require.Empty(t, gRuns.items, "a new face invalidates runs")
	})

	t.Run("AddFontCopiesItsData", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		buf := append([]byte(nil), data...)
		require.NoError(t, AddFont("copytest", 0, buf))

		for i := range buf {
			buf[i] = 0 // the caller reuses its buffer
		}

		run, width := PrepareText("copytest", 0, 16, "Hi")
		require.NotNil(t, run, "the registered face survives the caller's buffer")
		require.Greater(t, width, float32(0))
	})
}

func TestFontGet(t *testing.T) {
	t.Run("SyntheticBoldSmears", func(t *testing.T) {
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
	})

	t.Run("SyntheticItalicShears", func(t *testing.T) {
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
	})
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

func TestResolveFonts(t *testing.T) {
	t.Run("ResolveFontsSystemFamily", func(t *testing.T) {
		dir := t.TempDir()
		writeFont(t, dir, "synth.ttf", renamedFont(t, "Synth"))
		useFontDirs(t, dir)

		list := resolveFonts("Synth", 0)
		require.Len(t, list, 1)
		require.Nil(t, list[0].reg, "a system face, not a registered one")
		require.Equal(t, filepath.Join(dir, "synth.ttf"), list[0].path)

		s := openSlot("Synth", 0, 16)
		require.NotNil(t, s)
		require.Equal(t, filepath.Join(dir, "synth.ttf"), s.primary.path)

		w, ok := MeasureText("Synth", 0, 16, "Hi")
		require.True(t, ok)
		require.Greater(t, w, float32(0))

		// a CSS list: the system face is the primary, the rest are fallbacks
		list = resolveFonts("Synth, serif", 0)
		require.Len(t, list, 2)
		require.NotNil(t, list[1].reg, "the keyword family is the embedded Inter")
	})

	t.Run("GenericAndProbedFamilyFiles", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		serif := writeFont(t, dir, "DejaVuSerif.ttf", data)
		probe := writeFont(t, dir, "MyFont.ttf", data)
		useFontDirs(t, dir)
		t.Setenv("RASM_FONT", "")
		flushFontCaches()

		require.Equal(t, serif, resolveFonts("serif", 0)[0].path, "g_families serif")
		require.Equal(t, probe, resolveFonts("MyFont", 0)[0].path, "<Family>.ttf probe")
	})

	t.Run("FontListResolvesFallbacks", func(t *testing.T) {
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
	})
}

func TestOpenSlot(t *testing.T) {
	t.Run("NinthFallbackBeyondLongPrefix", func(t *testing.T) {
		names := make([]string, 10)
		for i := range 9 {
			names[i] = strings.Repeat("prefix", 6) + strconv.Itoa(i)
			require.NoError(t, AddFont(names[i], 0, goregular.TTF))
		}

		names[9] = "last-inter"
		require.NoError(t, AddFont(names[9], 0, mustFontBytes(t)))

		s := openSlot(strings.Join(names, ","), 0, 16)
		require.Len(t, s.fallbacks, 9)

		for r := rune(0x100); r < 0xffff; r++ {
			if !hasGlyph(s.primary, r) && hasGlyph(s.fallbacks[8], r) {
				require.Same(t, s.fallbacks[8], s.faceFor(r))

				return
			}
		}

		t.Fatal("expected Inter to cover a rune missing from Go Regular")
	})

	t.Run("LargeMasksAndAdvance", func(t *testing.T) {
		small := mustPrepare(t, "A", 512)
		large := mustPrepare(t, "A", 1024)
		require.InDelta(t, 2*small.advance, large.advance, 1)
		require.Greater(t, large.mh, small.mh)
		require.Len(t, large.Glyphs(), 1)

		run, width := PrepareText("", 0, 1024, strings.Repeat("W", 40000))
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
		useFontDirs(t, dir)

		s := openSlot("Style", FontBold, 16)
		require.NotNil(t, s)
		require.NotZero(t, s.primary.have&FontBold, "the OS/2 weight is the face's own bold")
		require.Zero(t, s.primary.synth&FontBold)
		require.Zero(t, s.primary.embolden)

		// a bold face asked italic: only the italic is synthesized
		s = openSlot("Style", FontBold|FontItalic, 16)
		require.NotNil(t, s)
		require.Equal(t, FontItalic, s.primary.synth)
	})

	t.Run("OpenSlotSkipsUnloadableSource", func(t *testing.T) {
		// a stale index entry (the file went away) gives way to the next entry
		src := &fontSource{path: filepath.Join(t.TempDir(), "goney.ttf")}
		require.Nil(t, sourceFace(src, 16, 0))

		// Use the default face if the entire list fails to load.
		dir := t.TempDir()
		path := writeFont(t, dir, "goney.ttf", renamedFont(t, "Goney"))
		useFontDirs(t, dir)
		require.True(t, fontNamedPathIs(t, "Goney", path))

		require.NoError(t, os.Remove(path))

		s := openSlot("Goney", 0, 16)
		require.NotNil(t, s)
		require.Empty(t, s.primary.path, "the embedded Inter draws it")

		w, ok := MeasureText("Goney", 0, 16, "Hi")
		require.True(t, ok)
		require.Greater(t, w, float32(0))
	})
}

func TestSourceFace(t *testing.T) {
	t.Run("UncachedBacking", func(t *testing.T) {
		dir := t.TempDir()
		useFontDirs(t, dir)

		data := renamedFont(t, "Large")
		writeFont(t, dir, "seguiemj.ttf", data)

		old := gFontData.budget

		gFontData.budget = int64(len(data))

		t.Cleanup(func() { gFontData.budget = old })

		for _, size := range []float32{16, 24, 32} {
			run, _ := PrepareText("Large", 0, size, "A")
			require.NotNil(t, run)
			require.NotEmpty(t, run.font.primary.path)
		}

		require.Empty(t, gFontData.items)
		require.Empty(t, gParsedFonts.items)
		require.Empty(t, gFaces.items)
		require.Empty(t, gSlots.items)
		require.Empty(t, gRuns.items)

		slot := openSlot("Inter, Large", 0, 16)
		require.Len(t, slot.fallbacks, 1)
		require.Empty(t, gSlots.items)

		run := runGet(openSlot("Inter", 0, 16), "A\uFE0FB\uFE0F")
		require.NotEmpty(t, run.layout[0].face.path)
		require.Same(t, run.layout[0].face, run.layout[1].face)
		require.Empty(t, gRuns.items)
	})

	t.Run("BackingEviction", func(t *testing.T) {
		dir := t.TempDir()
		useFontDirs(t, dir)

		data := renamedFont(t, "First")
		path := writeFont(t, dir, "first.ttf", data)
		other := writeFont(t, dir, "other.ttf", data)
		old := gFontData.budget

		gFontData.budget = int64(len(data)) + 4096

		t.Cleanup(func() { gFontData.budget = old })

		run, _ := PrepareText("First", 0, 16, "A")
		require.NotNil(t, run)
		require.Equal(t, path, run.font.primary.path)
		require.Same(t, run, runGet(run.font, "A"))
		require.NotEmpty(t, fontPathData(other))
		require.Empty(t, gParsedFonts.items)

		require.Empty(t, gFaces.items)
		require.Empty(t, gSlots.items)
		require.Empty(t, gRuns.items)
		require.NotEmpty(t, fontPathData(path))
		require.NotNil(t, runGet(run.font, "B"))
		require.Empty(t, gRuns.items)
	})

	t.Run("PerFaceEmboldenAdvance", func(t *testing.T) {
		src := &fontSource{reg: newRegistered("s", 0, mustFontBytes(t))}
		plain := sourceFace(src, 16, 0)
		bold := sourceFace(src, 16, FontBold)

		require.NotNil(t, plain)
		require.NotNil(t, bold)

		s := &fontSlot{px: 16, primary: plain, face: plain.face, ppem: plain.ppem}
		plainWidth := measureRun(s, "Hi")

		s.primary, s.face, s.ppem = bold, bold.face, bold.ppem

		boldWidth := measureRun(s, "Hi")
		require.Greater(t, boldWidth, plainWidth, "the glyph's own face adds the embolden")
	})

	t.Run("FaceCacheCachesPerFileAndSize", func(t *testing.T) {
		dir := t.TempDir()
		path := writeFont(t, dir, "cache.ttf", renamedFont(t, "Cache"))
		useFontDirs(t, dir)

		src := &fontSource{path: path}

		f16 := sourceFace(src, 16, 0)
		require.NotNil(t, f16)
		require.Same(t, f16, sourceFace(src, 16, 0), "same (file, index, style, px) reuses the face")
		require.NotSame(t, f16, sourceFace(src, 20, 0), "another size is another face")

		// the parsed font stays cached: a later slot at a new size doesn't reread
		require.NoError(t, os.Remove(path))
		require.NotNil(t, sourceFace(src, 24, 0))
	})
}

func TestInterFont(t *testing.T) {
	useFontDirs(t, t.TempDir())

	for _, family := range []string{"", " ", ",", " , , ", "Nope, , Inter"} {
		list := resolveFonts(family, 0)
		require.Len(t, list, 1, "%q resolves to one face", family)
		require.Same(t, interFont(), list[0].reg, "%q is the embedded Inter", family)
	}
}

func TestDefaultFont(t *testing.T) {
	t.Run("CallerOwned", func(t *testing.T) {
		first, err := DefaultFont()
		require.NoError(t, err)

		original := first[0]

		first[0] ^= 0xff

		second, err := DefaultFont()
		require.NoError(t, err)
		require.Equal(t, original, second[0])
		require.Equal(t, original, interFont().src[0])
	})

	t.Run("RasmFontOverridesDefaultFace", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		path := writeFont(t, dir, "custom.ttf", data)
		useFontDirs(t, dir)
		t.Setenv("RASM_FONT", path)
		flushFontCaches()

		list := resolveFonts("", 0)
		require.Len(t, list, 1, "RASM_FONT is the default face")
		require.Equal(t, path, list[0].path)
		require.Equal(t, path, resolveFonts("sans-serif", 0)[0].path)
		require.Equal(t, path, resolveFonts("Inter", 0)[0].path)
		require.Equal(t, path, resolveFonts("Arial", 0)[0].path, "an uninstalled fam-0 name")
		require.Empty(t, resolveFonts("serif", 0)[0].path, "serif is not fam 0")

		bad := writeFont(t, dir, "bad.ttf", []byte("not a font"))
		t.Setenv("RASM_FONT", bad)
		flushFontCaches()

		list = resolveFonts("", 0)
		require.Empty(t, list[0].path, "an unloadable RASM_FONT falls back to Inter")
	})

	t.Run("ExplicitFontPathFamily", func(t *testing.T) {
		data, err := DefaultFont()
		require.NoError(t, err)

		dir := t.TempDir()
		path := writeFont(t, dir, "explicit.ttf", data)
		useFontDirs(t, dir)
		t.Setenv("RASM_FONT", "")
		flushFontCaches()

		list := resolveFonts(path, 0)
		require.NotEmpty(t, list)
		require.Equal(t, path, list[0].path, "face_lookup step 2")
	})
}
