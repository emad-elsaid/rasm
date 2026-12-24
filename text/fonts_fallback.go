// SPDX-License-Identifier: GPL-3.0-or-later

package text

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

func fallbackGroup(cp rune) int {
	switch {
	case cp >= 0x1100 && cp <= 0x11ff,
		cp >= 0x3130 && cp <= 0x318f,
		cp >= 0xa960 && cp <= 0xa97f,
		cp >= 0xac00 && cp <= 0xd7ff:
		return fallbackHangul
	case cp >= 0x3040 && cp <= 0x30ff,
		cp >= 0x31f0 && cp <= 0x31ff,
		cp >= 0xff65 && cp <= 0xff9f:
		return fallbackKana
	case cp >= 0x2e80 && cp <= 0x2fdf,
		cp >= 0x3000 && cp <= 0x303f,
		cp >= 0x3400 && cp <= 0x4dbf,
		cp >= 0x4e00 && cp <= 0x9fff,
		cp >= 0xf900 && cp <= 0xfaff,
		cp >= 0xff00 && cp <= 0xffef,
		cp >= 0x20000 && cp <= 0x3ffff:
		return fallbackHan
	case cp >= 0x0e00 && cp <= 0x0e7f:
		return fallbackThai
	case cp >= 0x0900 && cp <= 0x0dff:
		return fallbackIndic
	case cp == 0x2764,
		cp >= 0x1f300 && cp <= 0x1faff:
		return fallbackEmoji
	case cp >= 0x2000 && cp <= 0x2bff,
		cp >= 0x1f000 && cp <= 0x1faff:
		return fallbackSymbols
	}

	return fallbackAny
}

func boldFiles(group int) string {
	return [fallbackGroups]string{
		"", "", "", "", "",
		"seguisym.ttf|NotoSansSymbols2-Regular.ttf|DejaVuSans-Bold.ttf",
		"seguiemj.ttf|seguisym.ttf|NotoSansSymbols2-Regular.ttf",
		"NotoSans-Bold.ttf|segoeuib.ttf|arialbd.ttf|DejaVuSans-Bold.ttf",
	}[group]
}

func regularFiles(group int) string {
	return [fallbackGroups]string{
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
	}[group]
}

// fallbackFilesFor lists candidate filenames in priority order, separated by pipes.
func fallbackFilesFor(group, bold int) string {
	if group < 0 || group >= fallbackGroups {
		return ""
	}

	if bold != 0 {
		return boldFiles(group)
	}

	return regularFiles(group)
}

type genericFamily struct {
	names string
	files [4]string
}

func genericFiles() [2]genericFamily {
	return [2]genericFamily{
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
}

// runScript infers Japanese from kana, Korean from Hangul and Chinese otherwise on the first missing Han glyph.
type runScript struct {
	bundled []*fontFace
	faces   map[string]*fontFace
	text    []rune
	han     int // fallbackKana / _Hangul / _Han; -1 until looked for
}

func (rs *runScript) bundledFace(s *fontSlot, r rune, style int) *fontFace {
	if rs.bundled == nil {
		for _, reg := range s.owner.bundledFonts() {
			f := s.owner.sourceFace(&fontSource{reg: reg}, s.px, style)

			rs.bundled = append(rs.bundled, f)
		}
	}

	for _, f := range rs.bundled {
		if f != nil && hasGlyph(f, r) {
			return f
		}
	}

	return nil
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
func (rs *runScript) coveringFace(tr *Resources, path string, style int, cp rune, px int) *fontFace {
	var f *fontFace

	if rs != nil {
		f = rs.faces[path]
	}

	if f == nil {
		f = tr.sourceFace(tr.groupSource(path), px, style)
	}

	if !hasGlyph(f, cp) {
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
		g := fallbackGroup(rs.text[i])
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
