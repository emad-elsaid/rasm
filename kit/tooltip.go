// Tooltips: the wrapped text, the rect below the hovered button and its
// damage. Faithful port of kit_core.c's tip_wrap_len, tooltip_text,
// tooltip_rect, draw_tooltip and hide_tooltip (interface_region_tooltip.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "strings"

// Portions of the line height and the wrap width (interface_region_tooltip.cc).
const (
	tipSpacer   = 0.3
	tipPaddingX = 1.95
	tipPaddingY = 1.28
	tipMaxWidth = 600
)

// ctxRenderer is a context's frame renderer; a fresh one measures before
// the first frame has begun.
func ctxRenderer(ctx *Context) *Renderer {
	if ctx != nil && ctx.RD != nil {
		return ctx.RD
	}
	return NewRenderer()
}

// tipWrapLen is tip_wrap_len: bytes of the next wrapped line (Typographical |
// HardLimit): break at the last space that fits, else inside the word at a
// UTF-8 boundary.
func (rd *Renderer) tipWrapLen(s string, maxw float32) int {
	if rd.TextWidth(s, false) <= maxw {
		return len(s)
	}
	brk := -1
	for i := 1; i < len(s); i++ {
		if s[i] == ' ' {
			if rd.TextWidth(s[:i], false) > maxw {
				break
			}
			brk = i
		}
	}
	if brk > 0 {
		return brk
	}
	i := 1
	for i < len(s) && s[i]&0xC0 == 0x80 {
		i++
	}
	for j := i; j < len(s); {
		k := j + 1
		for k < len(s) && s[k]&0xC0 == 0x80 {
			k++
		}
		if rd.TextWidth(s[:k], false) > maxw {
			break
		}
		i = k
		j = k
	}
	return i
}

// tooltipText lays out (and with `r`, draws) the tooltip text. The first
// line uses the theme's text color, later lines a value color blended 20%
// toward the background. Returns the text height; width in rw.
func (rd *Renderer) tooltipText(ctx *Context, r *Rect, rw *float32) float32 {
	s := ""
	if ctx.TipNode != nil {
		s = ctx.TipNode.Desc
	}
	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	wrap := fmaxf(h, fminf(tipMaxWidth*settingsNow().scale, float32(ctx.WinW)-padX))
	var value [4]uint8
	for i := 0; i < 3; i++ {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}
	value[3] = 255
	y, w := float32(0), float32(0)
	for para := 0; ; para++ {
		line := s
		hasNL := false
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			line = s[:nl]
			hasNL = true
		}
		p := line
		for {
			n := rd.tipWrapLen(p, wrap)
			w = fmaxf(w, rd.TextWidth(p[:n], false))
			if r != nil {
				lr := R(r.Xmin, int(float32(r.Ymin)+0.5*padY+y), r.W(), int(h))
				color := value
				if para == 0 {
					color = rd.Theme.Tooltip.Text
				}
				rd.TextOut(float32(r.Xmin)+0.5*padX, rd.TextBaseline(lr), p[:n], color, false)
			}
			y += h
			p = p[n:]
			for len(p) > 0 && p[0] == ' ' {
				p = p[1:]
			}
			if len(p) == 0 {
				break
			}
		}
		if !hasNL {
			break
		}
		if para == 0 {
			y += h * tipSpacer
		}
		s = s[strings.IndexByte(s, '\n')+1:]
	}
	if rw != nil {
		*rw = w
	}
	return y
}

// TooltipRect is tooltip_rect: anchored below the hovered widget at the
// pointer's x, padded, clamped inside the window; moved above the pointer
// when it would cover it near the bottom.
func TooltipRect(ctx *Context, r *Rect) {
	if ctx.TipNode == nil {
		*r = Rect{}
		return
	}
	rd := ctxRenderer(ctx)
	var fontw float32
	fonth := rd.tooltipText(ctx, nil, &fontw)
	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	br := ctx.TipNode.nodeRect()
	initX := float32(ctx.TipX)
	initY := float32(br.Ymax) + 6*settingsNow().scale
	tw := int(fontw + padX + 0.5)
	th := int(fonth + padY + 0.5)
	tx := int(initX - 0.2*h - padX)
	ty := int(initY + 0.2*h)
	cx, cy := int(5*settingsNow().scale), int(7*settingsNow().scale)
	tx = max(cx, min(tx, ctx.WinW-cx-tw))
	ty = max(cy, min(ty, ctx.WinH-cy-th))
	// near the bottom and overlapping the pointer: move up by 3 lines
	if ctx.TipX >= tx && ctx.TipX < tx+tw && ctx.TipY >= ty && ctx.TipY < ty+th &&
		ty+th > ctx.WinH*3/4 {
		ty -= int(3 * h)
	}
	*r = R(tx, ty, tw, th)
}

// drawTooltip is draw_tooltip.
func (rd *Renderer) drawTooltip(ctx *Context) {
	if ctx.TipShown == 0 || ctx.TipNode == nil || ctx.TipNode.Desc == "" {
		return
	}
	r := ctx.TipRect
	rd.WidgetTooltipBack(r)
	rd.tooltipText(ctx, &r, nil)
}

// openPopupTooltip is bk_open_popup's tooltip step. Unlike hide_tooltip it
// damages the raw rect, without the shown tooltip's shadow margin.
func (ctx *Context) openPopupTooltip() {
	ctx.TipSerial++
	if ctx.TipShown != 0 {
		ctx.TipShown = 0
		ctx.dirtyRect(ctx.TipRect)
	}
}

// tooltipShow is BK_timer's show step: lay out the rect, then damage it.
func (ctx *Context) tooltipShow() {
	ctx.TipShown = 1
	TooltipRect(ctx, &ctx.TipRect)
	ctx.tooltipDamage()
}

// tooltipDamage dirties the shown tooltip's rect with its shadow margin.
func (ctx *Context) tooltipDamage() {
	r := ctx.TipRect
	ctx.damageGrown(R(r.Xmin-12, r.Ymin-12, r.W()+24, r.H()+24), 0)
}
