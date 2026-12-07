// The theme, the metrics, and the drawing helpers the widget classes
// share. Faithful port of the BKTheme/BKWCol structs, the metrics of
// kit_intern.h and kit_draw.c's clip stack and text-in-rect.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"os"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// WCol is a widget color set (Blender's uiWidgetColors).
type WCol struct {
	Outline, OutlineSel, Inner, InnerSel, Item, Text, TextSel [4]uint8
	Shaded                                                    uint8
	Shadetop                                                  int16
	Shadedown                                                 int16
	Roundness                                                 float32
	// what BUI adds over Blender's: theme "border.width" and friends
	BorderExtra   float32 // the outline is 1 + this wide; <= -1: no outline
	SquareCorners uint8   // CNR_* corners drawn square whatever the layout asks
	NoEmboss      uint8   // nonzero: no emboss line under the widget
}

// Theme is BKTheme.
type Theme struct {
	Regular, Tool, Toggle, Radio, Option, Textfield, Num, Numslider, Menu,
	Pulldown, MenuBack, MenuItem, ListItem, Box, Scroll, Progress, Tooltip,
	Tab, PieMenu, Curve WCol
	RegionBg, HeaderBg, TabsBg                         [4]uint8
	PanelHeader, PanelBack, PanelSubBack, PanelOutline [4]uint8
	Text, TextHi, Emboss, Cursor, Selection            [4]uint8
	MenuShadowFac                                      float32
	MenuShadowWidth                                    int
	PanelRoundness                                     float32
	FileBack, FileText, FileHeader, FileRowAlternate   [4]uint8
	NodeBack, NodeGrid, NodeWire, NodeBody, NodeOutline,
	NodeSelected, NodeActive [4]uint8
	AreaHeader                                       [4]uint8
	EditorBorder, EditorOutline, EditorOutlineActive [4]uint8
}

// the active theme and its generation (bk_theme, bk_theme_gen)
var (
	activeTheme = DarkTheme
	themeName   = "dark"
	themeLight  bool
	themeGen    int
	themeMarked bool // a theme was chosen: BUI_THEME no longer applies
)

// ActiveTheme returns the live theme (bk_theme).
func ActiveTheme() *Theme { return &activeTheme }

// ThemeGen is BK_theme_generation: contexts redraw when it moves.
func ThemeGen() int { return themeGen }

// ThemeName is BK_theme_name.
func ThemeName() string {
	themeEnvInit()
	return themeName
}

// SetTheme is BK_set_theme: false for an unknown name (the theme
// stays). "dark"/"light", any case; Blender's preset names work too
// ("Blender Dark", "blender_light"). Every context relayouts and redraws.
func SetTheme(name string) bool {
	themeMarked = true // bk_theme_mark_set, even for an unknown name
	if name == "" {    // only a NULL name becomes dark in the C; "" is unknown
		return false
	}
	if setRegisteredTheme(name) {
		return true
	}
	t := themeFromName(name)
	if t < 0 {
		return false
	}
	themeFrom(t)
	return true
}

// themeFromName is bk_theme_from_name: -1 unknown, 0 dark, 1 light.
func themeFromName(name string) int {
	s := strings.ToLower(name)
	if strings.HasPrefix(s, "blender") {
		s = strings.TrimLeft(s[len("blender"):], " _-")
	}
	switch s {
	case "dark", "default":
		return 0
	case "light":
		return 1
	}
	return -1
}

// themeEnvInit is bk_theme_env_init: BUI_THEME names the first theme
// unless SetTheme already chose one. Registered names win over the
// presets; the C's `t > 0` skips dark because dark is the default.
func themeEnvInit() {
	if themeMarked {
		return
	}
	themeMarked = true
	env := os.Getenv("BUI_THEME")
	if env == "" {
		return
	}
	if setRegisteredTheme(env) {
		return
	}
	t := themeFromName(env)
	if t >= 0 && (t == 1) != ThemeIsLight() {
		themeFrom(t)
	} else if t < 0 {
		themeLight = false // the default is dark
	}
}

func themeFrom(light int) {
	themeLight = light != 0
	if themeLight {
		activeTheme = LightTheme
		themeName = "light"
	} else {
		activeTheme = DarkTheme
		themeName = "dark"
	}
	activeDef = nil
	resetAppliedText() // leaving a custom theme that set the text
	themeChanged()
}

// ThemeIsLight is bk_theme_is_light.
func ThemeIsLight() bool { return themeLight }

// -- metrics ----------------------------------------------------------

var (
	scaleFac     float32 = 1  // bk_scale_fac: U.pixelsize
	fontPoints   float32 = 11 // BK_font_size_points: UI_DEFAULT_TEXT_POINTS
	textShadowOn bool    = true
)

// textScale is bk_text_scale: the per-node font scale while
// measuring or drawing it.
var textScale float32 = 1

// withTextScale runs fn with the node's text scale active, as
// bk_natural and draw_tree_in do around measure and draw.
func withTextScale(n *Node, fn func()) {
	saved := textScale
	textScale = 1
	if n.FontScale > 0 {
		textScale = n.FontScale
	}
	fn()
	textScale = saved
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SetScale is BK_set_scale (1 = 20 px widgets), clamped to [0.5, 4].
func SetScale(scale float32) {
	scaleFac = clampf(scale, 0.5, 4)
	MeasureReset()
}

// Scale is BK_scale.
func Scale() float32 { return scaleFac }

// SetTextShadow is BK_set_text_shadow.
func SetTextShadow(on bool) { textShadowOn = on }

// textShadowStyle is bk_text_shadow: 0 none, 1 the widget drop shadow,
// 3 the 3x3 blurred one (panel titles). Widget classes set it around
// their text, as the C does.
var textShadowStyle = 1

// SetTextShadowStyle is a direct bk_text_shadow assignment.
func SetTextShadowStyle(style int) { textShadowStyle = style }

// TextShadowStyle returns bk_text_shadow.
func TextShadowStyle() int { return textShadowStyle }

// TextShadow is BK_text_shadow.
func TextShadow() bool { return textShadowOn }

// dpi is bk_dpi: U.dpi = int(72 * scale).
func dpi() int { return int(72*scaleFac + 1e-4) }

// Px is bk_px: U.pixelsize = max(1, dpi / 64) in integer division.
func Px() float32 { return float32(maxi(1, dpi()/64)) }

// Unit is bk_unit: round(18 * dpi/72) + 2*pixelsize. Scale 1 -> 20.
func Unit() int {
	return iround(18*(float32(dpi())/72)) + 2*int(Px())
}

// SetFont is BK_set_font.
var fontFamily string

// SetFont is BK_set_font: the cached widths are of the old family.
func SetFont(family string) {
	fontFamily = family
	MeasureReset()
}

// FontFamily is bk_font_family.
func FontFamily() string { return fontFamily }

// SetFontSize is BK_set_font_size, in points, clamped to [6, 48].
func SetFontSize(points float32) {
	fontPoints = clampf(points, 6, 48)
	MeasureReset()
}

// FontSizePoints is BK_font_size_points.
func FontSizePoints() float32 { return fontPoints }

// FontSize is bk_font_size: the UI text size in pixels, at the
// current text scale.
func FontSize() float32 {
	return floorf(fontPoints*scaleFac*textScale + 0.5)
}

// LineHeight is bk_line_height.
func LineHeight() float32 { return floorf(FontSize()*1.45 + 0.5) }

// Pad is bk_pad: UI_TEXT_MARGIN_X * widget_unit.
func Pad() int { return int(floorf(0.4*float32(Unit()) + 0.5)) }

// spaceY is Blender's uiStyle buttonspacey.
func spaceY() int { return maxi(1, iround(2*scaleFac)) }

// spaceX is Blender's uiStyle buttonspacex.
func spaceX() int { return iround(0.2 * float32(Unit())) }

func iround(v float32) int { return int(floorf(v + 0.5)) }

func floorf(v float32) float32 { return float32(math.Floor(float64(v))) }

// -- drawing (kit_draw.c's BKDraw) -------------------------------------

// Draw is the active frame's state (bk_draw).
type Draw struct {
	R    *gpu.Raster
	Clip [4]int   // current clip (x0, y0, x1, y1)
	Ctx  *Context // the context being drawn (image waiters)
}

// Active is bk_draw, set by the frame loop before drawing.
var Active Draw

const clipStackMax = 32

var clipStack [clipStackMax][4]int
var clipN int

func clipApply() {
	if Active.R != nil {
		w := maxi(1, Active.Clip[2]-Active.Clip[0])
		h := maxi(1, Active.Clip[3]-Active.Clip[1])
		Active.R.SetClip(Active.Clip[0], Active.Clip[1], w, h)
	}
}

// ClipReset is bk_clip_reset.
func ClipReset(w, h int) {
	clipN = 0
	Active.Clip = [4]int{0, 0, w, h}
	clipApply()
}

// ClipPush is bk_clip_push. An empty intersection clips everything:
// an offscreen rect, so nothing draws.
func ClipPush(x, y, w, h int) {
	if clipN < clipStackMax {
		clipStack[clipN] = Active.Clip
	}
	clipN++
	c := &Active.Clip
	c[0] = maxi(c[0], x)
	c[1] = maxi(c[1], y)
	c[2] = mini(c[2], x+w)
	c[3] = mini(c[3], y+h)
	if c[2] <= c[0] || c[3] <= c[1] {
		c[0], c[1], c[2], c[3] = -10, -10, -9, -9
	}
	clipApply()
}

// ClipPop is bk_clip_pop.
func ClipPop() {
	if clipN > 0 {
		clipN--
		if clipN < clipStackMax {
			Active.Clip = clipStack[clipN]
		}
	}
	clipApply()
}

// ClipVisible is bk_clip_visible.
func ClipVisible(r Rect) bool {
	c := &Active.Clip
	return r.Xmax > c[0] && r.Xmin < c[2] && r.Ymax > c[1] && r.Ymin < c[3]
}

func mini(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// RGBA converts a theme byte color to floats (bk_rgba).
func RGBA(c [4]uint8) [4]float32 {
	return [4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, float32(c[3]) / 255}
}

// RGBAAlpha is bk_rgba_alpha.
func RGBAAlpha(c [4]uint8, alpha float32) [4]float32 {
	out := RGBA(c)
	out[3] *= alpha
	return out
}

// Fill is bk_fill.
func Fill(x, y, w, h float32, c [4]uint8) { Active.R.FillRect(x, y, w, h, RGBA(c)) }

// FillF is bk_fill_f.
func FillF(x, y, w, h float32, c [4]float32) { Active.R.FillRect(x, y, w, h, c) }

// RoundBox is bk_roundbox: a widget base with the same color inside,
// outline and inner, pixelsize 1 (corner masks included).
func RoundBox(x, y, w, h, rad float32, corners int, c [4]float32) {
	Active.R.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: rad, Radi: rad, Corners: corners,
		Inner1: c, Inner2: c, Outline: c, Pixelsize: 1,
	})
}

// TextBaseline is bk_text_baseline: centered on the ascender
// (Inter: ~0.72 em).
func TextBaseline(r Rect) float32 {
	return float32(r.Ymin) + float32(r.H())*0.5 + FontSize()*0.36
}

// textPad mirrors g_text_pad (-1: bk_pad()).
var textPad = -1

// TextWidth is bk_text_width; a failed measure falls back to an
// estimate, as the C does.
func TextWidth(s string, bold bool) float32 {
	w, ok := gpu.MeasureText(fontFamily, textFlags(bold), FontSize(), s)
	if !ok {
		return float32(len(s)) * FontSize() * 0.55
	}
	return w
}

func textFlags(bold bool) int {
	if bold {
		return gpu.FontBold
	}
	return 0
}

// TextIn is bk_text_in: draw `s` inside rect with alignment, ellipsized
// when it does not fit; returns the drawn width.
func TextIn(r Rect, s string, color [4]uint8, align int, bold bool) float32 {
	return TextInPad(r, s, color, align, bold, Pad())
}

// TextInPad is bk_text_in_pad.
func TextInPad(r Rect, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	if s == "" {
		return 0
	}
	if pad < 0 {
		pad = Pad() // g_text_pad < 0 falls back to bk_pad()
	}
	if strings.Contains(s, "\n") { // multi-line: a centered block of lines
		lines := 1 + strings.Count(s, "\n")
		lh := LineHeight()
		y := float32(r.Ymin) + (float32(r.H())-float32(lines)*lh)*0.5
		widest := float32(0)
		for {
			end := strings.IndexByte(s, '\n')
			line := s
			if end >= 0 {
				line = s[:end]
			}
			if len(line) > 511 { // char buf[512]
				line = line[:511]
			}
			lr := R(r.Xmin, int(y), r.W(), int(lh))
			if w := TextInPad(lr, line, color, align, bold, pad); w > widest {
				widest = w
			}
			if end < 0 {
				break
			}
			s = s[end+1:]
			y += lh
		}
		return widest
	}
	avail := float32(r.W() - 2*pad)
	// fit_with_ellipsis: the widest prefix that fits, with … when cut
	fit, ell := fitWithEllipsis(s, avail, bold)
	prefix := fit
	if ell {
		prefix = fit[:len(fit)-len("…")]
	}
	n := len(prefix)
	if n > 508 { // BK_MIN(n, sizeof(buf) - 4)
		n = 508
	}
	drawn := prefix[:n]
	if ell {
		drawn += "…"
	}
	tw := TextWidth(drawn, bold)
	var x float32
	if align == AlignLeft {
		x = float32(r.Xmin + pad)
	} else if align == AlignRight {
		x = float32(r.Xmax-pad) - tw
	} else {
		x = float32(r.Xmin) + (float32(r.W())-tw)*0.5
	}
	base := TextBaseline(r)
	ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
	TextOut(x, base, drawn, color, bold)
	if textUnderline >= 0 && textUnderline < n && textUnderline < len(drawn) {
		// widget_draw_text: a "_" glyph centered under its character
		gx := TextWidth(prefix[:textUnderline], bold)
		gw := TextWidth(prefix[:textUnderline+1], bold) - gx
		uw := TextWidth("_", bold)
		TextOut(x+gx+(gw-uw)*0.5, base+Px(), "_", color, bold)
	}
	ClipPop()
	return tw
}

// TextOut is bk_text (no rect, no clipping): the widget shadow, then
// the text, both on whole pixels.
func TextOut(x, baseline float32, s string, color [4]uint8, bold bool) {
	Active.R.SetFont(fontFamily, textFlags(bold))
	px := floorf(x + 0.5)
	py := floorf(baseline + 0.5)
	c := RGBA(color)
	shadow := 0
	if TextShadow() {
		shadow = textShadowStyle
	}
	if shadow == 1 {
		// black at half the text's alpha, 1 px down (shady = -1)
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		Active.R.DrawText(px, py+1, s, FontSize(), sc)
	} else if shadow == 3 {
		// BLF's 3x3 blur kernel (1 2 1 / 2 4 2 / 1 2 1) / 16 as weighted copies
		k := [3]float32{1, 2, 1}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				sc := [4]float32{0, 0, 0, 0.5 * c[3] * k[dx+1] * k[dy+1] / 16}
				Active.R.DrawText(px+float32(dx), py+1+float32(dy), s, FontSize(), sc)
			}
		}
	}
	Active.R.DrawText(px, py, s, FontSize(), c)
}

// ContentWidth is bk_content_width.
func ContentWidth(s string, icon int, bold bool) float32 {
	w := float32(0)
	if s != "" {
		w = TextWidth(s, bold)
	}
	if icon != 0 {
		w += float32(IconSize())
		if s != "" {
			w += 0.25 * float32(Unit())
		}
	}
	return w
}

// IconSize is bk_icon_size.
func IconSize() int { return iround(0.8 * float32(Unit())) }

// Label alignment (BK_ALIGN_*).
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)

// fitWithEllipsis is kit_draw.c's fit_with_ellipsis: the widest prefix
// of s that fits `avail`, flagging when it was cut.
func fitWithEllipsis(s string, avail float32, bold bool) (string, bool) {
	if TextWidth(s, bold) <= avail {
		return s, false
	}
	const ellipsis = "…"
	avail -= TextWidth(ellipsis, bold)
	for n := len(s); n > 0; {
		// back up to a rune boundary (n == len(s): the whole string)
		for n < len(s) && n > 0 && (s[n]&0xC0) == 0x80 {
			n--
		}
		if TextWidth(s[:n], bold) <= avail {
			return s[:n] + ellipsis, true
		}
		n--
	}
	return ellipsis, true // nothing fits: the ellipsis alone
}
