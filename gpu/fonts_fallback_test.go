// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFallbackGroupMapping(t *testing.T) {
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
			require.Equal(t, tt.group, fallbackGroup(int(tt.cp)), "U+%04X", tt.cp)
		})
	}
}

func TestFallbackFileLists(t *testing.T) {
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

func TestGroupFindOrder(t *testing.T) {
	dir := t.TempDir()
	data := mustFontBytes(t)
	writeFont(t, dir, "DejaVuSans.ttf", data)
	writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", data)
	writeFont(t, dir, "NotoSans-Regular.ttf", data)
	useFontDirs(t, dir)

	// both have the en dash; the list order decides
	f := groupFind(fallbackSymbols, 0, 0x2013, 16)
	require.NotNil(t, f)
	require.Equal(t, filepath.Join(dir, "NotoSansSymbols2-Regular.ttf"), f.path)
	require.True(t, hasGlyph(f, 0x2013))

	// until the first is installed
	noSymbols := t.TempDir()
	writeFont(t, noSymbols, "DejaVuSans.ttf", data)
	useFontDirs(t, noSymbols)
	f = groupFind(fallbackSymbols, 0, 0x2013, 16)
	require.NotNil(t, f)
	require.Equal(t, filepath.Join(noSymbols, "DejaVuSans.ttf"), f.path)

	// a codepoint of no group takes the any list
	f = groupFind(fallbackAny, 0, 'A', 16)
	require.NotNil(t, f)
	require.Equal(t, filepath.Join(noSymbols, "DejaVuSans.ttf"), f.path)
	require.True(t, hasGlyph(f, 'A'))

	// past the list end
	require.Nil(t, groupFace(fallbackSymbols, 0, 0, 99, 16))
}

func TestSystemFallbackByScript(t *testing.T) {
	dir := t.TempDir()
	data := mustFontBytes(t)
	writeFont(t, dir, "NotoSans-Regular.ttf", data)
	writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", data)
	useFontDirs(t, dir)

	// the script's own group wins over the any list
	f := systemFallback(0x2013, 0, nil, 16)
	require.NotNil(t, f)
	require.Equal(t, filepath.Join(dir, "NotoSansSymbols2-Regular.ttf"), f.path)

	// emoji with no emoji face installed falls back to the any list
	f = systemFallback(0x2764, 0, nil, 16)
	require.NotNil(t, f)
	require.Equal(t, filepath.Join(dir, "NotoSans-Regular.ttf"), f.path)

	// no script face and no any face with the glyph: none
	require.Nil(t, systemFallback(0x0e01, 0, nil, 16), "no Thai font")
	require.Nil(t, systemFallback(0x4e00, 0, nil, 16), "no Han font")
	require.Nil(t, systemFallback(0x4e00, 0, newRunScript([]rune("漢あ"), 0), 16))
}

func TestFallbackFaceOwnStyle(t *testing.T) {
	dir := t.TempDir()
	regular := mustFontBytes(t)
	writeFont(t, dir, "NotoSansSymbols2-Regular.ttf", regular)
	useFontDirs(t, dir)

	// a fallback face's bold comes from its OS/2 weight, never its name
	f := groupFind(fallbackSymbols, FontBold, 0x2013, 16)
	require.NotNil(t, f)
	require.Zero(t, f.have&FontBold)
	require.NotZero(t, f.synth&FontBold, "a regular fallback is smeared bold")
	require.Greater(t, f.embolden, float32(0))

	// with a really bold file there is nothing to synthesize
	boldDir := t.TempDir()
	bold := append([]byte(nil), regular...)
	patchWeight(t, bold, 700)
	writeFont(t, boldDir, "NotoSansSymbols2-Regular.ttf", bold)
	useFontDirs(t, boldDir)

	f = groupFind(fallbackSymbols, FontBold, 0x2013, 16)
	require.NotNil(t, f)
	require.NotZero(t, f.have&FontBold)
	require.Zero(t, f.synth&FontBold)
	require.Zero(t, f.embolden)

	// italic is always synthesized on a fallback face, even an italic file
	italicDir := t.TempDir()
	italic := append([]byte(nil), regular...)
	patchItalic(t, italic)
	writeFont(t, italicDir, "NotoSansSymbols2-Regular.ttf", italic)
	useFontDirs(t, italicDir)
	f = groupFind(fallbackSymbols, FontItalic, 0x2013, 16)
	require.NotNil(t, f)
	require.NotZero(t, f.synth&FontItalic)
}

func TestFaceListSynthIsPerFace(t *testing.T) {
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
}

func TestSystemFaceStyleFromOS2(t *testing.T) {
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
}

func TestBlitGlyphPerFaceStyle(t *testing.T) {
	mask := image.NewAlpha(image.Rect(0, 0, 1, 1))
	mask.Pix[0] = 255
	dr := image.Rect(2, 1, 3, 2)

	plain := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(plain, mask, image.Point{}, dr, 2, &fontFace{})
	require.Equal(t, byte(255), plain.Pix[1*plain.Stride+2])
	require.Zero(t, plain.Pix[1*plain.Stride+3])

	// synthetic bold smears right by the face's embolden
	bold := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(bold, mask, image.Point{}, dr, 2, &fontFace{embolden: 2})

	for x := 2; x <= 4; x++ {
		require.Equal(t, byte(255), bold.Pix[1*bold.Stride+x], "x=%d", x)
	}
	require.Zero(t, bold.Pix[1*bold.Stride+5])

	// synthetic italic shears about the baseline; 5 rows above 0.2 is one
	// whole pixel
	italic := image.NewGray(image.Rect(0, 0, 8, 4))
	blitGlyph(italic, mask, image.Point{}, dr, 6, &fontFace{synth: FontItalic})
	require.Zero(t, italic.Pix[1*italic.Stride+2])
	require.Equal(t, byte(255), italic.Pix[1*italic.Stride+3])
}

func TestPerFaceEmboldenAdvance(t *testing.T) {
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
}

func TestControlCodesKeepPrimary(t *testing.T) {
	s := fontGet("", 0, 16)
	require.NotNil(t, s)

	rs := newRunScript([]rune("a"), 0)
	for _, r := range []rune{'\x00', '\x01', '\n', ' '} {
		require.Same(t, s.primary, s.pick(r, rs, false), "U+%04X", r)
	}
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

func TestEmptyCSSEntriesSkipped(t *testing.T) {
	useFontDirs(t, t.TempDir())

	for _, family := range []string{"", " ", ",", " , , ", "Nope, , Inter"} {
		list := resolveFonts(family, 0)
		require.Len(t, list, 1, "%q resolves to one face", family)
		require.Same(t, interFont(), list[0].reg, "%q is the embedded Inter", family)
	}
}

// The installed Han fallback: skipped when the machine has no CJK font.
func TestSystemFallbackHanIntegration(t *testing.T) {
	if groupFind(fallbackHan, 0, 0x4e00, 16) == nil {
		t.Skip("no installed Han font")
	}
	s := fontGet("", 0, 16)
	require.NotNil(t, s)

	for _, flags := range []int{0, FontHanJA, FontHanKO} {
		rs := newRunScript([]rune("漢"), flags)
		f := s.pick('漢', rs, false)
		require.NotNil(t, f)
		require.NotSame(t, s.primary, f, "flags %d takes a system face", flags)
		require.True(t, hasGlyph(f, '漢'))
		require.NotEmpty(t, f.path)
	}

	run, width := PrepareText("", 0, 16, "漢カ")
	require.NotNil(t, run)
	require.Greater(t, width, float32(0))
}

// The installed emoji face: skipped when the machine has no colour/symbol
// emoji font with U+2764.
func TestSystemFallbackEmojiIntegration(t *testing.T) {
	want := groupFind(fallbackEmoji, 0, 0x2764, 16)
	if want == nil {
		t.Skip("no installed emoji font with U+2764")
	}
	s := fontGet("", 0, 16)
	require.NotNil(t, s)
	chosen := s.pick(0x2764, newRunScript([]rune("❤\uFE0F"), 0), true)
	require.Same(t, want, chosen, "a U+FE0F request takes the emoji face")
	require.True(t, hasGlyph(chosen, 0x2764))

	run, width := PrepareText("", 0, 16, "❤\uFE0F")
	require.NotNil(t, run)
	require.Greater(t, width, float32(0))
}
