// The frame renderer: the raster, the clip stack and the text state.
// Replaces the C's process-global bk_draw (kit_draw.c's BKDraw) so a
// context can render independently of every other context.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// Renderer is one frame's drawing state: bk_draw, per context.
type Renderer struct {
	R     *gpu.Raster
	Ctx   *Context // the context drawing, for image waiters
	Theme *Theme   // this context's theme

	Clip [4]int // current clip (x0, y0, x1, y1)

	TextScale    float32 // bk_text_scale: the node's font scale
	ViewScale    float32 // local pixels per unit in a zoomable view; zero uses the context scale
	Shadow       int     // bk_text_shadow: 0 none, 1 drop, 3 blurred
	Underline    int     // byte start to underline, -1 none
	UnderlineEnd int     // byte end to underline

	measureText func(string, int, float32, string) (float32, bool)

	stack      [][4]int
	frameStack []*Renderer
	shaders    *shaderState
}

// NewRenderer is a renderer with no raster: measuring needs the text
// state but no pixels.
func NewRenderer() *Renderer {
	return &Renderer{TextScale: 1, Shadow: TextShadowStyle(), Underline: -1, UnderlineEnd: -1, Theme: ActiveTheme()}
}

// RendererOf is the renderer a node draws and measures with: its context's,
// or a bare one when the node is not in a context yet.
func RendererOf(n *Node) *Renderer {
	if ctx := n.Ctx(); ctx != nil && ctx.RD != nil {
		ctx.RD.Ctx = ctx
		ctx.RD.Theme = ctx.ThemeSnapshot()
		if current := ctx.RD.currentFrame(); current != nil {
			current.Ctx = ctx
			current.Theme = ctx.ThemeSnapshot()

			return current
		}
		if n.layoutScale > 0 && ctx.RD.ViewScale == 0 {
			// Pointer and keyboard handlers need the same metrics as the last layout.
			local := *ctx.RD
			local.ViewScale = n.layoutScale

			return &local
		}

		return ctx.RD
	}

	return NewRenderer()
}

// BeginFrame is bk_clip_reset plus the frame's raster.
func (rd *Renderer) BeginFrame(r *gpu.Raster, w, h int) {
	rd.R = r
	if r != nil {
		r.SetFont(FontFamily(), textFlags(false))
	}
	rd.measureText = r.MeasureTextFunc()
	rd.stack = rd.stack[:0]
	rd.Clip = [4]int{0, 0, w, h}
	rd.clipApply()
}

// EndFrame drops the frame's raster: the renderer measures only.
func (rd *Renderer) EndFrame() {
	rd.closeShaders()
	rd.R = nil
	rd.stack = rd.stack[:0]
}

// ClipReset is bk_clip_reset.
func (rd *Renderer) ClipReset(w, h int) {
	rd.stack = rd.stack[:0]
	rd.Clip = [4]int{0, 0, w, h}
	rd.clipApply()
}

// ClipPush is bk_clip_push. An empty intersection clips everything:
// an offscreen rect, so nothing draws.
func (rd *Renderer) ClipPush(x, y, w, h int) {
	rd.stack = append(rd.stack, rd.Clip)
	c := &rd.Clip
	c[0] = max(c[0], x)
	c[1] = max(c[1], y)
	c[2] = min(c[2], x+w)
	c[3] = min(c[3], y+h)
	if c[2] <= c[0] || c[3] <= c[1] {
		c[0], c[1], c[2], c[3] = -10, -10, -9, -9
	}
	rd.clipApply()
}

// ClipPop is bk_clip_pop.
func (rd *Renderer) ClipPop() {
	if n := len(rd.stack); n > 0 {
		rd.Clip = rd.stack[n-1]
		rd.stack = rd.stack[:n-1]
	}
	rd.clipApply()
}

// ClipVisible is bk_clip_visible.
func (rd *Renderer) ClipVisible(r Rect) bool {
	c := &rd.Clip

	return r.Xmax > c[0] && r.Xmin < c[2] && r.Ymax > c[1] && r.Ymin < c[3]
}

// Fill is bk_fill.
func (rd *Renderer) Fill(x, y, w, h float32, c [4]uint8) {
	rd.R.FillRect(x, y, w, h, RGBA(c))
}

// FillF is bk_fill_f.
func (rd *Renderer) FillF(x, y, w, h float32, c [4]float32) {
	rd.R.FillRect(x, y, w, h, c)
}

// RoundBox is bk_roundbox: a widget base with the same color inside,
// outline and inner, pixelsize 1 (corner masks included).
func (rd *Renderer) RoundBox(x, y, w, h, rad float32, corners int, c [4]float32) {
	rd.R.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: rad, Radi: rad, Corners: corners,
		Inner1: c, Inner2: c, Outline: c, Pixelsize: 1,
	})
}

// FontSize is bk_font_size: the UI text size in pixels, at the
// renderer's text scale.
func (rd *Renderer) FontSize() float32 {
	ts := rd.TextScale
	if ts == 0 {
		ts = 1
	}

	return FloorF(settingsNow().fontPoints*rd.Scale()*ts + 0.5)
}

// LineHeight is bk_line_height.
func (rd *Renderer) LineHeight() float32 {
	return FloorF(rd.FontSize()*1.45 + 0.5)
}

// TextBaseline is bk_text_baseline: centered on the ascender
// (Inter: ~0.72 em).
func (rd *Renderer) TextBaseline(r Rect) float32 {
	return float32(r.Ymin) + float32(r.H())*0.5 + rd.FontSize()*0.36
}

// TextWidth is bk_text_width; a failed measure falls back to an
// estimate, as the C does.
func (rd *Renderer) TextWidth(s string, bold bool) float32 {
	family, flags, size := settingsNow().fontFamily, textFlags(bold), rd.FontSize()
	var w float32
	var ok bool

	switch {
	case rd.measureText != nil:
		w, ok = rd.measureText(family, flags, size, s)
	case rd.R != nil:
		w, ok = rd.R.MeasureText(family, flags, size, s)
	default:
		w, ok = gpu.MeasureText(family, flags, size, s)
	}
	if !ok {
		return float32(len(s)) * rd.FontSize() * 0.55
	}

	return w
}

// TextIn is bk_text_in: draw `s` inside rect with alignment, ellipsized
// when it does not fit; returns the drawn width.
func (rd *Renderer) TextIn(r Rect, s string, color [4]uint8, align int, bold bool) float32 {
	return rd.TextInPad(r, s, color, align, bold, rd.Pad())
}

// TextInPad is bk_text_in_pad.
func (rd *Renderer) TextInPad(r Rect, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	if s == "" {
		return 0
	}
	if pad < 0 {
		pad = rd.Pad() // g_text_pad < 0 falls back to bk_pad()
	}
	if strings.Contains(s, "\n") {
		return rd.textLines(r, s, color, align, bold, pad)
	}
	avail := float32(r.W() - 2*pad)
	// fit_with_ellipsis: the widest prefix that fits, with … when cut
	fit, ell := rd.fitWithEllipsis(s, avail, bold)
	prefix := fit
	if ell {
		prefix = fit[:len(fit)-len("…")]
	}
	n := min(len(prefix),
		// BK_MIN(n, sizeof(buf) - 4)
		508)
	drawn := prefix[:n]
	if ell {
		drawn += "…"
	}
	tw := rd.TextWidth(drawn, bold)
	var x float32

	switch align {
	case AlignLeft:
		x = float32(r.Xmin + pad)
	case AlignRight:
		x = float32(r.Xmax-pad) - tw
	default:
		x = float32(r.Xmin) + (float32(r.W())-tw)*0.5
	}
	base := rd.TextBaseline(r)
	rd.ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
	rd.TextOut(x, base, drawn, color, bold)
	if rd.Underline >= 0 && rd.Underline < rd.UnderlineEnd && rd.UnderlineEnd <= len(drawn) {
		// widget_draw_text: a "_" glyph centered under its character
		gx := rd.TextWidth(prefix[:rd.Underline], bold)
		gw := rd.TextWidth(prefix[:rd.UnderlineEnd], bold) - gx
		uw := rd.TextWidth("_", bold)
		rd.TextOut(x+gx+(gw-uw)*0.5, base+rd.Px(), "_", color, bold)
	}
	rd.ClipPop()

	return tw
}

// TextOut is bk_text (no rect, no clipping): the widget shadow, then
// the text, both on whole pixels.
func (rd *Renderer) TextOut(x, baseline float32, s string, color [4]uint8, bold bool) {
	rd.R.SetFont(settingsNow().fontFamily, textFlags(bold))
	px := FloorF(x + 0.5)
	py := FloorF(baseline + 0.5)
	c := RGBA(color)
	shadow := 0
	if TextShadow() {
		shadow = rd.Shadow
	}

	switch shadow {
	case 1:
		// black at half the text's alpha, 1 px down (shady = -1)
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	case 3:
		// BLF's 3x3 blur kernel (1 2 1 / 2 4 2 / 1 2 1) / 16 as weighted copies
		k := [3]float32{1, 2, 1}

		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				sc := [4]float32{0, 0, 0, 0.5 * c[3] * k[dx+1] * k[dy+1] / 16}
				rd.R.DrawText(px+float32(dx), py+1+float32(dy), s, rd.FontSize(), sc)
			}
		}
	}
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

// ContentWidth is bk_content_width.
func (rd *Renderer) ContentWidth(s string, icon int, bold bool) float32 {
	w := float32(0)
	if s != "" {
		w = rd.TextWidth(s, bold)
	}
	if icon != 0 {
		w += float32(rd.IconSize())
		if s != "" {
			w += 0.25 * float32(rd.Unit())
		}
	}

	return w
}

func (rd *Renderer) pushFrame(frame *Renderer) {
	rd.frameStack = append(rd.frameStack, frame)
}

func (rd *Renderer) popFrame(frame *Renderer) {
	n := len(rd.frameStack)
	if n == 0 || rd.frameStack[n-1] != frame {
		panic("kit: render frame stack corrupted")
	}
	rd.frameStack = rd.frameStack[:n-1]
}

func (rd *Renderer) currentFrame() *Renderer {
	if n := len(rd.frameStack); n > 0 {
		return rd.frameStack[n-1]
	}

	return nil
}

// clipApply pushes the clip into the raster.
func (rd *Renderer) clipApply() {
	if rd.R != nil {
		w := max(1, rd.Clip[2]-rd.Clip[0])
		h := max(1, rd.Clip[3]-rd.Clip[1])
		rd.R.SetClip(rd.Clip[0], rd.Clip[1], w, h)
	}
}

func (rd *Renderer) textLines(r Rect, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	lines := 1 + strings.Count(s, "\n")
	lh := rd.LineHeight()
	y := float32(r.Ymin) + (float32(r.H())-float32(lines)*lh)*0.5
	widest := float32(0)

	for line := range strings.SplitSeq(s, "\n") {
		if len(line) > 511 { // char buf[512]
			line = line[:511]
		}
		lr := R(r.Xmin, int(y), r.W(), int(lh))
		if w := rd.TextInPad(lr, line, color, align, bold, pad); w > widest {
			widest = w
		}
		y += lh
	}

	return widest
}

// fitWithEllipsis is kit_draw.c's fit_with_ellipsis: the widest prefix
// of s that fits `avail`, flagging when it was cut.
func (rd *Renderer) fitWithEllipsis(s string, avail float32, bold bool) (string, bool) {
	if rd.TextWidth(s, bold) <= avail {
		return s, false
	}
	const ellipsis = "…"
	avail -= rd.TextWidth(ellipsis, bold)

	for n := len(s); n > 0; {
		// back up to a rune boundary (n == len(s): the whole string)
		for n < len(s) && n > 0 && (s[n]&0xC0) == 0x80 {
			n--
		}
		if rd.TextWidth(s[:n], bold) <= avail {
			return s[:n] + ellipsis, true
		}
		n--
	}

	return ellipsis, true // nothing fits: the ellipsis alone
}
