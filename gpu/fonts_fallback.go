// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font/opentype"
)

// Fallback groups select fonts by script, with fallbackAny covering the rest.
const (
	fallbackHangul = iota
	fallbackKana
	fallbackHan
	fallbackThai
	fallbackIndic
	fallbackSymbols
	fallbackEmoji
	fallbackAny
	fallbackGroups
)

type fallbackRange struct {
	lo, hi rune
	group  int
}

// shared: all faces classify missing runes by the same Unicode ranges.
var fallbackRanges = []fallbackRange{
	{0x1100, 0x11ff, fallbackHangul},
	{0x3130, 0x318f, fallbackHangul},
	{0xa960, 0xa97f, fallbackHangul},
	{0xac00, 0xd7ff, fallbackHangul},
	{0x3040, 0x30ff, fallbackKana},
	{0x31f0, 0x31ff, fallbackKana},
	{0xff65, 0xff9f, fallbackKana},
	{0x2e80, 0x2fdf, fallbackHan},
	{0x3000, 0x303f, fallbackHan},
	{0x3400, 0x4dbf, fallbackHan},
	{0x4e00, 0x9fff, fallbackHan},
	{0xf900, 0xfaff, fallbackHan},
	{0xff00, 0xffef, fallbackHan},
	{0x20000, 0x3ffff, fallbackHan},
	{0x0e00, 0x0e7f, fallbackThai},
	{0x0900, 0x0dff, fallbackIndic},
	{0x2764, 0x2764, fallbackEmoji},
	{0x1f300, 0x1faff, fallbackEmoji},
	{0x2000, 0x2bff, fallbackSymbols},
	{0x1f000, 0x1faff, fallbackSymbols},
}

func fallbackGroup(cp int) int {
	for i := range fallbackRanges {
		if rune(cp) >= fallbackRanges[i].lo && rune(cp) <= fallbackRanges[i].hi {
			return fallbackRanges[i].group
		}
	}

	return fallbackAny
}

// shared: every script group prefers a real bold face before synthesizing bold.
var fallbackBoldFiles = [fallbackGroups]string{
	"", "", "", "", "",
	"seguisym.ttf|NotoSansSymbols2-Regular.ttf|DejaVuSans-Bold.ttf",
	"seguiemj.ttf|seguisym.ttf|NotoSansSymbols2-Regular.ttf",
	"NotoSans-Bold.ttf|segoeuib.ttf|arialbd.ttf|DejaVuSans-Bold.ttf",
}

// shared: all regular faces try bundled Noto before Windows, macOS and Linux fonts.
var fallbackRegularFiles = [fallbackGroups]string{
	// Hangul
	"NotoSansKR-Regular.otf|malgun.ttf|AppleSDGothicNeo.ttc|NotoSansCJK-Regular.ttc|" +
		"NotoSansCJKkr-Regular.otf",
	// kana
	"NotoSansJP-Regular.otf|YuGothM.ttc|meiryo.ttc|msgothic.ttc|Hiragino Sans GB.ttc|" +
		"NotoSansCJK-Regular.ttc|NotoSansCJKjp-Regular.otf",
	// Han
	"NotoSansSC-Regular.otf|msyh.ttc|YuGothM.ttc|simsun.ttc|PingFang.ttc|Hiragino Sans GB.ttc|" +
		"NotoSansCJK-Regular.ttc|NotoSansCJKsc-Regular.otf",
	// Thai
	"NotoSansThai-Regular.ttf|LeelawUI.ttf|leelawui.ttf|Thonburi.ttc",
	// Indic: Noto has a font per script and the first that has the glyph draws;
	// Nirmala has every script (16 files at most)
	"NotoSansDevanagari-Regular.ttf|NotoSansBengali-Regular.ttf|NotoSansGurmukhi-Regular.ttf|" +
		"NotoSansTamil-Regular.ttf|NotoSansTelugu-Regular.ttf|NotoSansGujarati-Regular.ttf|" +
		"Nirmala.ttf|Kohinoor.ttc|NotoSansKannada-VF.ttf|NotoSansMalayalam-VF.ttf|" +
		"NotoSansOriya-Regular.ttf|NotoSansDevanagari-VF.ttf|NotoSansGurmukhi-VF.ttf|" +
		"NotoSansBengali-VF.ttf|NotoSansTelugu-VF.ttf|NotoSansTamil-VF.ttf",
	// symbols (Android's Noto symbols are subset in two files)
	"seguisym.ttf|seguiemj.ttf|Apple Symbols.ttf|NotoSansSymbols2-Regular.ttf|" +
		"NotoSansSymbols-Regular-Subsetted.ttf|NotoSansSymbols-Regular-Subsetted2.ttf|DejaVuSans.ttf",
	// emoji: the colour fonts first
	"seguiemj.ttf|Apple Color Emoji.ttc|NotoColorEmoji.ttf|seguisym.ttf|Apple Symbols.ttf|DejaVuSans.ttf",
	// anything else (Arabic, Hebrew, Greek and Cyrillic beyond the UI font ...)
	"NotoSans-Regular.ttf|NotoSansArabic-Regular.ttf|NotoSansHebrew-Regular.ttf|segoeui.ttf|arial.ttf|" +
		"ArialHB.ttc|GeezaPro.ttc|DejaVuSans.ttf|Roboto-Regular.ttf",
}

// fallbackFilesFor lists candidate filenames in priority order, separated by pipes.
func fallbackFilesFor(group, bold int) string {
	if group < 0 || group >= fallbackGroups {
		return ""
	}

	if bold != 0 {
		return fallbackBoldFiles[group]
	}

	return fallbackRegularFiles[group]
}

// shared: contexts reuse font path lookups, including misses stored as empty strings.
var foundFiles = newTextCache[string, string](1 << 20)

// shared: reading a font's OS/2 style once serves every size of that face.
var groupStyles = newTextCache[string, int](1 << 20)

// findFontFile returns the first readable path in search order or an empty string.
func findFontFile(name string) string {
	path, ok := foundFiles.get(name)
	if ok {
		return path
	}

	generation := gTextGen.Load()

	path = ""

	for _, dir := range fontDirs() {
		p := dir + "/" + name
		st, err := os.Stat(p)

		if err != nil || !st.Mode().IsRegular() {
			continue
		}

		data := fontPathData(p)
		if data == nil {
			continue
		}

		if _, err := opentype.ParseCollection(data); err != nil {
			continue // corrupt here, a later folder may have a good one
		}

		path = p

		break
	}

	if path == "" && name != "" {
		for _, candidate := range indexReady().paths {
			if sameName(filepath.Base(candidate), name) {
				path = candidate

				break
			}
		}
	}

	return foundFiles.putCurrent(name, path, int64(len(name))+int64(len(path)), generation)
}

// shared: family aliases resolve to the same ordered file candidates in every context.
var genericFiles = []struct {
	names string
	files [4]string
}{
	{
		"|mono|monospace|ui-monospace|tkfixedfont|courier|courier new|consolas|menlo|dejavu sans mono|liberation mono|",
		[4]string{
			"consola.ttf|DejaVuSansMono.ttf|LiberationMono-Regular.ttf|NotoSansMono-Regular.ttf|Menlo.ttc|cour.ttf",
			"consolab.ttf|DejaVuSansMono-Bold.ttf|LiberationMono-Bold.ttf|NotoSansMono-Bold.ttf|courbd.ttf",
			"consolai.ttf|DejaVuSansMono-Oblique.ttf|LiberationMono-Italic.ttf|couri.ttf",
			"consolaz.ttf|DejaVuSansMono-BoldOblique.ttf|LiberationMono-BoldItalic.ttf|courbi.ttf",
		},
	},
	{
		"|serif|ui-serif|times|times new roman|georgia|dejavu serif|liberation serif|",
		[4]string{
			"times.ttf|DejaVuSerif.ttf|LiberationSerif-Regular.ttf|NotoSerif-Regular.ttf|Times New Roman.ttf|Times.ttc",
			"timesbd.ttf|DejaVuSerif-Bold.ttf|LiberationSerif-Bold.ttf|NotoSerif-Bold.ttf|Times New Roman Bold.ttf",
			"timesi.ttf|DejaVuSerif-Italic.ttf|LiberationSerif-Italic.ttf|NotoSerif-Italic.ttf|Times New Roman Italic.ttf",
			"timesbi.ttf|DejaVuSerif-BoldItalic.ttf|LiberationSerif-BoldItalic.ttf|NotoSerif-BoldItalic.ttf|Times New Roman Bold Italic.ttf",
		},
	},
}

// genericSource resolves generic monospace and serif families by filename.
func genericSource(name string, style int) *fontSource {
	for _, g := range genericFiles {
		if !familyListed(g.names, name) {
			continue
		}

		want := style & (FontBold | FontItalic)
		if want != 0 {
			if path := firstFile(g.files[want]); path != "" {
				return &fontSource{family: name, flags: want, path: path}
			}
		}

		if path := firstFile(g.files[0]); path != "" {
			return &fontSource{family: name, flags: 0, path: path}
		}

		return nil
	}

	return nil
}

// firstFile returns the first installed filename in list order.
func firstFile(list string) string {
	for name := range strings.SplitSeq(list, "|") {
		if name == "" {
			continue
		}

		if path := findFontFile(name); path != "" {
			return path
		}
	}

	return ""
}

// familyFileProbe tries filenames derived from the family name.
func familyFileProbe(name string) *fontSource {
	squashed := strings.ReplaceAll(name, " ", "")
	for _, f := range []string{name + ".ttf", squashed + ".ttf", name + ".otf", squashed + "-Regular.ttf"} {
		if path := findFontFile(f); path != "" {
			return &fontSource{family: name, path: path}
		}
	}

	return nil
}

// groupSource uses OS/2 weight for bold and always synthesizes italic.
func groupSource(path string) *fontSource {
	flags, ok := groupStyles.get(path)
	if !ok {
		generation := gTextGen.Load()

		flags = fontDataOS2Style(fontPathData(path), 0) & FontBold
		groupStyles.putCurrent(path, flags, int64(len(path)), generation)
	}

	return &fontSource{path: path, flags: flags}
}

// groupFace loads candidate k at the requested size and synthesizes missing styles.
func groupFace(g, bold, style, k, px int) *fontFace {
	if k < 0 || g < 0 || g >= fallbackGroups {
		return nil
	}

	names := strings.Split(fallbackFilesFor(g, bold), "|")
	if k >= len(names) {
		return nil
	}

	path := findFontFile(names[k])
	if path == "" {
		return nil
	}

	return sourceFace(groupSource(path), px, style)
}

// groupFind selects the first face covering cp, trying bold before regular for bold text.
func groupFind(g, style, cp, px int, rs *runScript) *fontFace {
	bold := 0
	if style&FontBold != 0 {
		bold = 1
	}

	for w := bold; w >= 0; w-- {
		for name := range strings.SplitSeq(fallbackFilesFor(g, w), "|") {
			path := findFontFile(name)
			if path == "" {
				continue
			}

			if f := rs.coveringFace(path, style, cp, px); f != nil {
				return f
			}
		}
	}

	return nil
}

// runScript infers Japanese from kana, Korean from Hangul and Chinese otherwise on the first missing Han glyph.
type runScript struct {
	faces map[string]*fontFace
	text  []rune
	han   int // fallbackKana / _Hangul / _Han; -1 until looked for
}

// newRunScript gives explicit language flags priority over script detection.
func newRunScript(text []rune, flags int) *runScript {
	han := -1
	if flags&FontHanJA != 0 {
		han = fallbackKana
	} else if flags&FontHanKO != 0 {
		han = fallbackHangul
	}

	return &runScript{text: text, han: han}
}

// Reuse a fallback within one layout even when its file exceeds the cache budget.
func (rs *runScript) coveringFace(path string, style, cp, px int) *fontFace {
	var f *fontFace

	if rs != nil {
		f = rs.faces[path]
	}

	if f == nil {
		f = sourceFace(groupSource(path), px, style)
	}

	if !hasGlyph(f, rune(cp)) {
		return nil
	}

	if rs != nil {
		if rs.faces == nil {
			rs.faces = make(map[string]*fontFace)
		}

		rs.faces[path] = f
	}

	return f
}

func runHanGroup(rs *runScript) int {
	for i := 0; rs.han < 0 && i < len(rs.text); i++ {
		g := fallbackGroup(int(rs.text[i]))
		if g == fallbackKana || g == fallbackHangul {
			rs.han = g
		} else {
			rs.han = -1
		}
	}

	if rs.han < 0 {
		rs.han = fallbackHan
	}

	return rs.han
}

// systemFallback searches the character's script before trying all scripts, preferring real bold when requested.
func systemFallback(cp, style int, rs *runScript, px int) *fontFace {
	group := fallbackGroup(cp)
	if group == fallbackHan && rs != nil {
		han := runHanGroup(rs)
		if han != fallbackHan {
			if f := groupFind(han, style, cp, px, rs); f != nil {
				return f // Japanese or Korean forms of the character
			}
		}
	}

	f := groupFind(group, style, cp, px, rs)
	if f != nil || group == fallbackAny {
		return f
	}

	return groupFind(fallbackAny, style, cp, px, rs)
}
