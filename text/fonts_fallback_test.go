// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.

package text

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFallbackGroup(t *testing.T) {
	for _, tt := range []struct {
		cp    rune
		group int
	}{
		{0x1100, fallbackHangul},
		{0x3130, fallbackHangul},
		{0xa960, fallbackHangul},
		{0xac00, fallbackHangul},
		{0xd7ff, fallbackHangul},
		{0x3040, fallbackKana},
		{0x30ff, fallbackKana},
		{0x31f0, fallbackKana},
		{0xff65, fallbackKana},
		{0xff9f, fallbackKana},
		{0x2e80, fallbackHan},
		{0x3000, fallbackHan},
		{0x3400, fallbackHan},
		{0x4e00, fallbackHan},
		{0x9fff, fallbackHan},
		{0xf900, fallbackHan},
		{0xff00, fallbackHan},
		{0x20000, fallbackHan},
		{0x3ffff, fallbackHan},
		{0x0e00, fallbackThai},
		{0x0e7f, fallbackThai},
		{0x0900, fallbackIndic},
		{0x0dff, fallbackIndic},
		// emoji is listed before the symbols range that also covers 0x1F300
		{0x2764, fallbackEmoji},
		{0x1f300, fallbackEmoji},
		{0x1faff, fallbackEmoji},
		{0x2000, fallbackSymbols},
		{0x2bff, fallbackSymbols},
		{0x1f000, fallbackSymbols},
		{0x1fb00, fallbackAny},
		{'A', fallbackAny},
		{0x10fffd, fallbackAny},
		{0x1ffff, fallbackAny},
	} {
		t.Run(string(tt.cp), func(t *testing.T) {
			require.Equal(t, tt.group, fallbackGroup(tt.cp), "U+%04X", tt.cp)
		})
	}
}

func TestFallbackFilesFor(t *testing.T) {
	require.Equal(t, []string{
		"NotoSansKR-Regular.otf", "malgun.ttf", "AppleSDGothicNeo.ttc",
		"NotoSansCJK-Regular.ttc", "NotoSansCJKkr-Regular.otf",
	}, strings.Split(fallbackFilesFor(fallbackHangul, 0), "|"))

	symbols := strings.Split(fallbackFilesFor(fallbackSymbols, 0), "|")
	require.Equal(t, []string{
		"seguisym.ttf", "seguiemj.ttf", "Apple Symbols.ttf", "NotoSansSymbols2-Regular.ttf",
		"NotoSansSymbols-Regular-Subsetted.ttf", "NotoSansSymbols-Regular-Subsetted2.ttf",
		"DejaVuSans.ttf",
	}, symbols, "most wanted first")

	// the longest list: Indic, a font per script
	require.Len(t, strings.Split(fallbackFilesFor(fallbackIndic, 0), "|"), 16)

	// a group without bold faces falls back to its regular list
	for _, g := range []int{fallbackHangul, fallbackKana, fallbackHan, fallbackThai, fallbackIndic} {
		require.Empty(t, fallbackFilesFor(g, 1), "group %d has no bold list", g)
	}

	require.Equal(t, "seguisym.ttf", strings.Split(fallbackFilesFor(fallbackSymbols, 1), "|")[0])
	require.Equal(t, "seguiemj.ttf", strings.Split(fallbackFilesFor(fallbackEmoji, 1), "|")[0])
	require.Equal(t, "NotoSans-Bold.ttf", strings.Split(fallbackFilesFor(fallbackAny, 1), "|")[0])

	require.Empty(t, fallbackFilesFor(-1, 0))
	require.Empty(t, fallbackFilesFor(fallbackGroups, 0))
}

func TestRunHanGroup(t *testing.T) {
	for _, tt := range []struct {
		name  string
		text  string
		flags int
		want  int
	}{
		{"chinese", "漢字", 0, fallbackHan},
		{"japanese", "漢あ", 0, fallbackKana},
		{"korean", "漢한", 0, fallbackHangul},
		{"first of kana and hangul wins", "한あ", 0, fallbackHangul},
		{"kana after han", "漢あ한", 0, fallbackKana},
		{"the language hint decides", "漢字", FontHanJA, fallbackKana},
		{"the language hint decides (ko)", "漢字", FontHanKO, fallbackHangul},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rs := newRunScript(runRunes(tt.text), tt.flags)
			require.Equal(t, tt.want, runHanGroup(rs))
			// found once per run
			require.Equal(t, tt.want, runHanGroup(rs))
		})
	}
}

func TestResources_GroupFind(t *testing.T) {
	t.Run("GroupFindOrder", func(t *testing.T) {
		dir := t.TempDir()
		data := mustFontBytes(t)
		writeFont(t, dir, "DejaVuSans.ttf", data)
		writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", data)
		writeFont(t, dir, "NotoSans-Regular.ttf", data)

		tr := fontsIn(dir)

		// both have the en dash; the list order decides
		f := tr.groupFind(fallbackSymbols, 0, 0x2013, 16, nil)
		require.NotNil(t, f)
		require.Equal(t, filepath.Join(dir, "NotoSansSymbols2-Regular.ttf"), f.path)
		require.True(t, hasGlyph(f, 0x2013))

		// until the first is installed
		noSymbols := t.TempDir()
		writeFont(t, noSymbols, "DejaVuSans.ttf", data)

		tr = fontsIn(noSymbols)

		f = tr.groupFind(fallbackSymbols, 0, 0x2013, 16, nil)
		require.NotNil(t, f)
		require.Equal(t, filepath.Join(noSymbols, "DejaVuSans.ttf"), f.path)

		// a codepoint of no group takes the any list
		f = tr.groupFind(fallbackAny, 0, 'A', 16, nil)
		require.NotNil(t, f)
		require.Equal(t, filepath.Join(noSymbols, "DejaVuSans.ttf"), f.path)
		require.True(t, hasGlyph(f, 'A'))

		require.Nil(t, tr.groupFind(fallbackSymbols, 0, 0x10FFFD, 16, nil), "no candidate covers the rune")
	})

	t.Run("FallbackFaceOwnStyle", func(t *testing.T) {
		dir := t.TempDir()
		regular := mustFontBytes(t)
		writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", regular)

		tr := fontsIn(dir)

		// a fallback face's bold comes from its OS/2 weight, never its name
		f := tr.groupFind(fallbackSymbols, FontBold, 0x2013, 16, nil)
		require.NotNil(t, f)
		require.Zero(t, fontDataOS2Style(f.data, f.index)&FontBold)
		require.NotZero(t, f.synth&FontBold, "a regular fallback is smeared bold")
		require.Greater(t, f.embolden, float32(0))

		// with a really bold file there is nothing to synthesize
		boldDir := t.TempDir()

		bold := append([]byte(nil), regular...)
		patchWeight(t, bold, 700)
		writeFont(t, boldDir, "NotoSansSymbols2-Regular.ttf", bold)

		tr = fontsIn(boldDir)

		f = tr.groupFind(fallbackSymbols, FontBold, 0x2013, 16, nil)
		require.NotNil(t, f)
		require.NotZero(t, fontDataOS2Style(f.data, f.index)&FontBold)
		require.Zero(t, f.synth&FontBold)
		require.Zero(t, f.embolden)

		// italic is always synthesized on a fallback face, even an italic file
		italicDir := t.TempDir()

		italic := append([]byte(nil), regular...)
		patchItalic(t, italic)
		writeFont(t, italicDir, "NotoSansSymbols2-Regular.ttf", italic)

		tr = fontsIn(italicDir)

		f = tr.groupFind(fallbackSymbols, FontItalic, 0x2013, 16, nil)
		require.NotNil(t, f)
		require.NotZero(t, f.synth&FontItalic)
	})
}

func TestResources_SystemFallback(t *testing.T) {
	fonts := NewResources()

	t.Run("SystemFallbackByScript", func(t *testing.T) {
		dir := t.TempDir()
		data := mustFontBytes(t)
		writeFont(t, dir, "NotoSans-Regular.ttf", data)
		writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", data)

		tr := fontsIn(dir)

		// the script's own group wins over the any list
		f := tr.systemFallback(0x2013, 0, nil, 16)
		require.NotNil(t, f)
		require.Equal(t, filepath.Join(dir, "NotoSansSymbols2-Regular.ttf"), f.path)

		// emoji with no emoji face installed falls back to the any list
		f = tr.systemFallback(0x2764, 0, nil, 16)
		require.NotNil(t, f)
		require.Equal(t, filepath.Join(dir, "NotoSans-Regular.ttf"), f.path)

		// no script face and no any face with the glyph: none
		require.Nil(t, tr.systemFallback(0x0e01, 0, nil, 16), "no Thai font")
		require.Nil(t, tr.systemFallback(0x4e00, 0, nil, 16), "no Han font")
		require.Nil(t, tr.systemFallback(0x4e00, 0, newRunScript([]rune("漢あ"), 0), 16))
	})

	// The installed Han fallback: skipped when the machine has no CJK font.
	t.Run("SystemFallbackHanIntegration", func(t *testing.T) {
		if fonts.groupFind(fallbackHan, 0, 0x4e00, 16, nil) == nil {
			t.Skip("no installed Han font")
		}

		s := fonts.fontGet("", 0, 16)
		require.NotNil(t, s)

		for _, flags := range []int{0, FontHanJA, FontHanKO} {
			rs := newRunScript([]rune("漢"), flags)
			f := s.pick('漢', rs, false)
			require.NotNil(t, f)
			require.NotSame(t, s.primary, f, "flags %d takes a system face", flags)
			require.True(t, hasGlyph(f, '漢'))
			require.NotEmpty(t, f.path)
		}

		run, width := fonts.PrepareText("", 0, 16, "漢カ")
		require.NotNil(t, run)
		require.Greater(t, width, float32(0))
	})

	// The installed emoji face: skipped when the machine has no colour/symbol
	// emoji font with U+2764.
	t.Run("SystemFallbackEmojiIntegration", func(t *testing.T) {
		want := fonts.groupFind(fallbackEmoji, 0, 0x2764, 16, nil)
		if want == nil {
			t.Skip("no installed emoji font with U+2764")
		}

		s := fonts.fontGet("", 0, 16)
		require.NotNil(t, s)

		chosen := s.pick(0x2764, newRunScript([]rune("❤\uFE0F"), 0), true)
		require.Same(t, want, chosen, "a U+FE0F request takes the emoji face")
		require.True(t, hasGlyph(chosen, 0x2764))

		run, width := fonts.PrepareText("", 0, 16, "❤\uFE0F")
		require.NotNil(t, run)
		require.Greater(t, width, float32(0))
	})
}

func TestNewRunScript(t *testing.T) {
	fonts := NewResources()

	s := fonts.fontGet("", 0, 16)
	require.NotNil(t, s)

	rs := newRunScript([]rune("a"), 0)
	for _, r := range []rune{'\x00', '\x01', '\n', ' '} {
		require.Same(t, s.primary, s.pick(r, rs, false), "U+%04X", r)
	}
}

func TestResources_FindFontFile(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)

	badDir, goodDir := t.TempDir(), t.TempDir()
	writeFont(t, badDir, "NotoSansKR-Regular.otf", []byte("junk"))

	good := writeFont(t, goodDir, "NotoSansKR-Regular.otf", data)
	tr := fontsIn(badDir, goodDir)
	require.Equal(t, good, tr.findFontFile("NotoSansKR-Regular.otf"), "a corrupt file falls through")
}
