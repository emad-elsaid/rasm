// Fallback for scripts: the code point ranges of gpu_fonts.c (a script's
// characters), the installed font files that cover each range, and
// glyph_walk's per-glyph system fallback. A port of gpu_fonts.c's range
// table and per-group filename lists, verbatim, and of
// gpu_raster.c's system_fallback / group_find / run_han_group.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"os"
	"strings"

	"golang.org/x/image/font/opentype"
)

// Fallback groups (GPU_FALLBACK_*): the scripts a font is looked for by,
// and fallbackAny for what the others don't cover.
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

// fallbackRange is Range: a code point range and the group it draws as.
type fallbackRange struct {
	lo, hi rune
	group  int
}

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

// fallbackGroup is gpu_font_fallback_group: the group of code point cp.
func fallbackGroup(cp int) int {
	for i := range fallbackRanges {
		if rune(cp) >= fallbackRanges[i].lo && rune(cp) <= fallbackRanges[i].hi {
			return fallbackRanges[i].group
		}
	}

	return fallbackAny
}

// Bold faces, most wanted first (bold text drawn with a real bold face, not
// a smeared regular one); a group without one falls back to its regular.
var fallbackBoldFiles = [fallbackGroups]string{
	"", "", "", "", "",
	"seguisym.ttf|NotoSansSymbols2-Regular.ttf|DejaVuSans-Bold.ttf",
	"seguiemj.ttf|seguisym.ttf|NotoSansSymbols2-Regular.ttf",
	"NotoSans-Bold.ttf|segoeuib.ttf|arialbd.ttf|DejaVuSans-Bold.ttf",
}

// Most wanted first: the bundled Noto (BUI_FONT_DIR), then Windows, macOS,
// then Linux.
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

// fallbackFilesFor is gpu_font_fallback_files: the '|'-separated font file
// names of group, its bold faces when bold.
func fallbackFilesFor(group, bold int) string {
	if group < 0 || group >= fallbackGroups {
		return ""
	}
	if bold != 0 {
		return fallbackBoldFiles[group]
	}

	return fallbackRegularFiles[group]
}

// foundFiles maps a fallback file name to its path, "" when no font folder
// has it (group_face's cache of what was looked for).
var foundFiles = map[string]string{}

// groupStyles is face_bold's OS/2 read of a group file, by path.
var groupStyles = map[string]int{}

// findFontFile is face_from_file: the file `name` from the first font
// folder that has it, "" when none.
func findFontFile(name string) string {
	cacheMu.RLock()
	path, ok := foundFiles[name]
	cacheMu.RUnlock()
	if ok {
		return path
	}
	path = ""

	for _, dir := range fontDirs() {
		p := dir + "/" + name
		st, err := os.Stat(p)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		data := fontPathData(p)
		if data == nil {
			continue // unreadable: the C tries the next folder
		}
		if _, err := opentype.ParseCollection(data); err != nil {
			continue // corrupt here, a later folder may have a good one
		}
		path = p
		break
	}
	cacheMu.Lock()
	foundFiles[name] = path
	cacheMu.Unlock()

	return path
}

// Generic substitutes from g_families: mono and serif by file name.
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

// genericSource is g_families' face_from_files for mono/serif names.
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

// firstFile is face_from_files: the first listed name a font folder has.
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

// familyFileProbe is face_lookup step 5's "<Family>.ttf" probes.
func familyFileProbe(name string) *fontSource {
	squashed := strings.ReplaceAll(name, " ", "")
	for _, f := range []string{name + ".ttf", squashed + ".ttf", name + ".otf", squashed + "-Regular.ttf"} {
		if path := findFontFile(f); path != "" {
			return &fontSource{family: name, path: path}
		}
	}

	return nil
}

// groupSource is a fallback file's source: a fallback face's own slot takes
// bold from its OS/2 weight (face_bold) and italic never, so italic is
// always synthesized (be_font_open's own_face branch).
func groupSource(path string) *fontSource {
	cacheMu.RLock()
	flags, ok := groupStyles[path]
	cacheMu.RUnlock()
	if !ok {
		flags = fontDataOS2Style(fontPathData(path), 0) & FontBold
		cacheMu.Lock()
		groupStyles[path] = flags
		cacheMu.Unlock()
	}

	return &fontSource{path: path, flags: flags}
}

// groupFace is group_face: file k of group g's bold list (bold text wants a
// real bold face first), loaded at px in style's synthetic style.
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

// groupFind is group_find: the first of group g's installed faces (most
// wanted first) that has cp, in weight `style`'s bold, then regular. nil:
// none.
func groupFind(g, style, cp, px int) *fontFace {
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
			f := sourceFace(groupSource(path), px, style)
			if f != nil && hasGlyph(f, rune(cp)) {
				return f
			}
		}
	}

	return nil
}

// runScript is RunScript: what a run's Han characters draw as. Han is
// shared by Chinese, Japanese and Korean, so a run with kana is Japanese,
// one with Hangul Korean, and one with neither Chinese (the Han group's own
// faces). Found once per run, on its first Han character the run's fonts
// lack.
type runScript struct {
	text []rune
	han  int // fallbackKana / _Hangul / _Han; -1 until looked for
}

// newRunScript is glyph_walk's hint: a language the caller gives decides the
// run's Han faces; else its own text does.
func newRunScript(text []rune, flags int) *runScript {
	han := -1
	if flags&FontHanJA != 0 {
		han = fallbackKana
	} else if flags&FontHanKO != 0 {
		han = fallbackHangul
	}

	return &runScript{text: text, han: han}
}

// runHanGroup is run_han_group.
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

// systemFallback is system_fallback: the installed face for cp by its
// script, then any script; a bold face for bold text when the system has
// one. nil: none.
func systemFallback(cp, style int, rs *runScript, px int) *fontFace {
	group := fallbackGroup(cp)
	if group == fallbackHan && rs != nil {
		han := runHanGroup(rs)
		if han != fallbackHan {
			if f := groupFind(han, style, cp, px); f != nil {
				return f // Japanese or Korean forms of the character
			}
		}
	}
	f := groupFind(group, style, cp, px)
	if f != nil || group == fallbackAny {
		return f
	}

	return groupFind(fallbackAny, style, cp, px)
}
