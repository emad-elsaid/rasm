// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

// Renderer holds one context's raster, clip stack and text settings for a frame.
type Renderer struct {
	R        *gpu.Raster
	Ctx      *Context // the context drawing, for image waiters
	Theme    *Theme   // this context's theme
	painting *Base
	epoch    *LayoutEpoch
	icons    icons.Cache

	Clip [4]int // current clip (x0, y0, x1, y1)

	TextScale    float32 // Node font scale.
	ViewScale    float32 // local pixels per unit in a zoomable view; zero uses the context scale
	Shadow       int     // 0 for none, 1 for widgets, 3 for titles.
	Underline    int     // byte start to underline, -1 none
	UnderlineEnd int     // byte end to underline

	text        *gpu.TextResources
	measureText func(string, int, float32, string) (float32, bool)

	stack      [][4]int
	clipPeak   int
	frameStack []*Renderer
	lastFrame  *gpu.Raster
	shaders    *shaderState
}

// NewRenderer is a renderer with no raster: measuring needs the text
// state but no pixels.
func NewRenderer() *Renderer {
	return rendererWithTheme(DefaultTheme())
}

func rendererWithTheme(t *Theme) *Renderer {
	return &Renderer{TextScale: 1, Shadow: 1, Underline: -1, UnderlineEnd: -1, Theme: t}
}

// RendererOf is the renderer a node draws and measures with: its context's,
// or a bare one when the node is not in a context yet.
func RendererOf(widget Widget) *Renderer {
	n := BaseOf(widget)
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

			local.text = ctx.RD.TextResources()
			local.stack = slices.Clone(ctx.RD.stack)
			local.frameStack = nil
			local.ViewScale = n.layoutScale

			return &local
		}

		return ctx.RD
	}

	return NewRenderer()
}

// Sample returns a packed ARGB pixel from the last rendered buffer, if available.
func (rd *Renderer) Sample(x, y int) (uint32, bool) {
	if rd == nil {
		return 0, false
	}

	return rd.lastFrame.Sample(x, y)
}

// BeginFrame attaches the raster and resets clipping to the frame bounds.
func (rd *Renderer) BeginFrame(r *gpu.Raster, w, h int) {
	rd.clipPeak = 0
	rd.R = r

	if r != nil {
		r.SetTextResources(rd.TextResources())
		r.SetFont(rd.FontFamily(), rd.textFlags(false))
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

	if rd.clipPeak != 0 && rd.clipPeak < cap(rd.stack)/4 {
		rd.stack = nil
	}
}

// ClipReset clears the clip stack and restores the full drawing area.
func (rd *Renderer) ClipReset(w, h int) {
	rd.stack = rd.stack[:0]
	rd.Clip = [4]int{0, 0, w, h}
	rd.clipApply()
}

// ClipPush intersects the current clip with the rectangle, hiding all drawing if disjoint.
func (rd *Renderer) ClipPush(x, y, w, h int) {
	rd.stack = append(rd.stack, rd.Clip)
	rd.clipPeak = max(rd.clipPeak, len(rd.stack))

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

// ClipPop restores the previous clipping rectangle.
func (rd *Renderer) ClipPop() {
	if n := len(rd.stack); n > 0 {
		rd.Clip = rd.stack[n-1]
		rd.stack = rd.stack[:n-1]
	}

	rd.clipApply()
}

// ClipVisible reports whether r overlaps the current clip.
func (rd *Renderer) ClipVisible(r Rect) bool {
	c := &rd.Clip

	return r.Xmax > c[0] && r.Xmin < c[2] && r.Ymax > c[1] && r.Ymin < c[3]
}

// Fill paints a rectangle with an RGBA byte color.
func (rd *Renderer) Fill(x, y, w, h float32, c [4]uint8) {
	rd.R.FillRect(x, y, w, h, RGBA(c))
}

// FillF paints a rectangle with a floating-point RGBA color.
func (rd *Renderer) FillF(x, y, w, h float32, c [4]float32) {
	rd.R.FillRect(x, y, w, h, c)
}

// RoundBox fills a rectangle with the selected corners rounded.
func (rd *Renderer) RoundBox(x, y, w, h, rad float32, corners int, c [4]float32) {
	rd.R.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: rad, Radi: rad, Corners: corners,
		Inner1: c, Inner2: c, Outline: c, Pixelsize: 1,
	})
}

// FontSize returns the scaled UI font size in pixels.
func (rd *Renderer) FontSize() float32 {
	ts := rd.TextScale
	if ts == 0 {
		ts = 1
	}

	points := rd.Ctx.FontSizePoints()

	return FloorF(points*rd.Scale()*ts + 0.5)
}

// FontFamily returns the context's selected family or the shared default.
func (rd *Renderer) FontFamily() string {
	return rd.Ctx.FontFamily()
}

// TextMode returns the text rendering flags used for measurement and drawing.
func (rd *Renderer) TextMode() gpu.TextMode {
	return rd.Ctx.TextMode()
}

// TextShadow reports whether this context's text uses shadows.
func (rd *Renderer) TextShadow() bool {
	if rd.Ctx != nil {
		return rd.Ctx.TextShadow()
	}

	return !rd.ThemeSnapshot().NoTextShadow
}

// LineHeight returns the line spacing in pixels.
func (rd *Renderer) LineHeight() float32 {
	return FloorF(rd.FontSize()*1.45 + 0.5)
}

// TextBaseline places the baseline 0.36 em below the vertical center of r.
func (rd *Renderer) TextBaseline(r Rect) float32 {
	return float32(r.Ymin) + float32(r.H())*0.5 + rd.FontSize()*0.36
}

// TextResources returns the renderer's font registry and caches, private by default.
func (rd *Renderer) TextResources() *gpu.TextResources {
	if rd.text == nil {
		rd.text = gpu.NewTextResources()
	}

	return rd.text
}

// SetTextResources shares fonts and caches across renderers; nil selects a new private owner.
func (rd *Renderer) SetTextResources(text *gpu.TextResources) {
	rd.text = text
	if rd.R != nil {
		rd.R.SetTextResources(rd.TextResources())
	}
}

// MeasureText uses backend metrics when available, otherwise the renderer's fonts.
func (rd *Renderer) MeasureText(family string, flags int, size float32, s string) (float32, bool) {
	if rd.measureText != nil {
		return rd.measureText(family, flags, size, s)
	}

	if rd.R != nil {
		return rd.R.MeasureText(family, flags, size, s)
	}

	return rd.TextResources().MeasureText(family, flags, size, s)
}

// TextWidth returns the width in pixels, using an estimate if measurement fails.
func (rd *Renderer) TextWidth(s string, bold bool) float32 {
	w, ok := rd.MeasureText(rd.FontFamily(), rd.textFlags(bold), rd.FontSize(), s)
	if !ok {
		return float32(len(s)) * rd.FontSize() * 0.55
	}

	return w
}

// TextIn draws aligned text with an ellipsis if needed and returns the drawn width.
func (rd *Renderer) TextIn(r Rect, s string, color [4]uint8, align int, bold bool) float32 {
	return rd.TextInPad(r, s, color, align, bold, rd.Pad())
}

// TextInPad draws aligned text with explicit padding; a negative pad uses the default.
func (rd *Renderer) TextInPad(r Rect, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	if s == "" {
		return 0
	}

	if pad < 0 {
		pad = rd.Pad()
	}

	if strings.Contains(s, "\n") {
		return rd.textLines(r, s, color, align, bold, pad)
	}

	avail := float32(r.W() - 2*pad)
	drawn, ell := rd.fitWithEllipsis(s, avail, bold)
	prefix := drawn

	if ell {
		prefix = drawn[:len(drawn)-len("…")]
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

	if rd.Underline >= 0 && rd.Underline < rd.UnderlineEnd && rd.UnderlineEnd <= len(prefix) {
		// Center the underscore under its character.
		gx := rd.TextWidth(prefix[:rd.Underline], bold)
		gw := rd.TextWidth(prefix[:rd.UnderlineEnd], bold) - gx
		uw := rd.TextWidth("_", bold)
		rd.TextOut(x+gx+(gw-uw)*0.5, base+rd.Px(), "_", color, bold)
	}

	rd.ClipPop()

	return tw
}

// TextOut draws the shadow and text at whole-pixel coordinates without fitting to a box.
func (rd *Renderer) TextOut(x, baseline float32, s string, color [4]uint8, bold bool) {
	family, flags := rd.FontFamily(), rd.textFlags(bold)
	px := FloorF(x + 0.5)
	py := FloorF(baseline + 0.5)
	c := RGBA(color)
	// Both shadow styles use filtering.
	if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
		rd.R.SetFont(family, flags|gpu.FontShadow)

		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	}

	rd.R.SetFont(family, flags)
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

// ContentWidth measures the label, icon and any gap between them in pixels.
func (rd *Renderer) ContentWidth(s string, icon icons.Icon, bold bool) float32 {
	w := float32(0)
	if s != "" {
		w = rd.TextWidth(s, bold)
	}

	if !icon.IsZero() {
		w += float32(rd.IconSize())
		if s != "" {
			w += 0.25 * float32(rd.Unit())
		}
	}

	return w
}

func (rd *Renderer) pushFrame(frame *Renderer) {
	frame.takeIdleClips(rd)

	rd.frameStack = append(rd.frameStack, frame)
}

func (rd *Renderer) popFrame(frame *Renderer) {
	n := len(rd.frameStack)
	if n == 0 || rd.frameStack[n-1] != frame {
		panic("rasm: render frame stack corrupted")
	}

	rd.frameStack[n-1] = nil
	rd.frameStack = rd.frameStack[:n-1]
	rd.takeIdleClips(frame)
}

// Move unused storage, never sharing clip history between active frames.
func (rd *Renderer) takeIdleClips(from *Renderer) {
	if len(rd.stack) == 0 && len(from.stack) == 0 && cap(from.stack) > cap(rd.stack) {
		rd.stack, from.stack = from.stack, nil
	}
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
		lr := R(r.Xmin, int(y), r.W(), int(lh))
		if w := rd.TextInPad(lr, line, color, align, bold, pad); w > widest {
			widest = w
		}

		y += lh
	}

	return widest
}

// fitWithEllipsis reports truncation and returns just an ellipsis if no prefix fits.
func (rd *Renderer) fitWithEllipsis(s string, avail float32, bold bool) (string, bool) {
	if rd.TextWidth(s, bold) <= avail {
		return s, false
	}

	const ellipsis = "…"

	avail -= rd.TextWidth(ellipsis, bold)

	lo, hi := 0, len(s)
	for lo+1 < hi {
		mid := lo + (hi-lo)/2
		for mid < hi && s[mid]&0xc0 == 0x80 {
			mid++
		}

		if mid == hi {
			mid--
			for mid > lo && s[mid]&0xc0 == 0x80 {
				mid--
			}

			if mid == lo {
				break
			}
		}

		if rd.TextWidth(s[:mid], bold) <= avail {
			lo = mid
		} else {
			hi = mid
		}
	}

	return s[:lo] + ellipsis, true
}
