// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "strings"

type tooltip struct {
	node   *Base
	x, y   int
	serial int
	shown  bool
	rect   Rect
}

func (t *tooltip) forget(ctx *Context, subtree *Base) {
	if t.node != nil && t.node.IsWithin(subtree) {
		if t.shown && t.rect.W() > 0 && t.rect.H() > 0 {
			ctx.tooltipDamage()
		}

		*t = tooltip{serial: t.serial + 1}
	}
}

func (t *tooltip) arm(ctx *Context, target *Base, x, y int) {
	t.serial++

	if target == nil || target.Desc == "" || !ctx.Host.CanSchedule() {
		return
	}

	t.node, t.x, t.y = target, x, y

	serial := t.serial

	ctx.Host.After(tooltipDelay, func() {
		if serial == t.serial && ctx.Hover == target {
			t.show(ctx)
		}
	})
}

func (t *tooltip) show(ctx *Context) {
	if ctx.Grab != nil || t.shown || t.node == nil || t.node.Desc == "" {
		return
	}

	t.shown = true
	t.rect = TooltipRect(ctx)
	ctx.tooltipDamage()
}

// Tooltip spacing and wrap width.
const (
	tipSpacer   = 0.3
	tipPaddingX = 1.95
	tipPaddingY = 1.28
	tipMaxWidth = 600
)

// CtxRenderer is a context's frame renderer; a fresh one measures before
// the first frame has begun.
func CtxRenderer(ctx *Context) *Renderer {
	if ctx != nil && ctx.RD != nil {
		return ctx.RD
	}

	return NewRenderer()
}

// tipWrapLen breaks at the last space that fits or at a UTF-8 boundary within a word.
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

// tooltipText measures wrapped text and draws it when r is provided.
func (rd *Renderer) tooltipText(ctx *Context, r *Rect) (width, height float32) {
	s := ""
	if ctx.tip.node != nil {
		s = ctx.tip.node.Desc
	}

	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	wrap := max(h, min(tipMaxWidth*ctx.Scale(), float32(ctx.WinW)-padX))

	var value [4]uint8

	for i := range 3 {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}

	value[3] = 255

	for para := 0; ; para++ {
		p, rest, hasNL := strings.Cut(s, "\n")

		for {
			n := rd.tipWrapLen(p, wrap)

			width = max(width, rd.TextWidth(p[:n], false))

			if r != nil {
				y := float32(r.Ymin) + 0.5*padY + height
				lr := R(r.Xmin, int(y), r.W(), int(h))
				color := value

				if para == 0 {
					color = rd.Theme.Tooltip.Text
				}

				rd.TextOut(float32(r.Xmin)+0.5*padX, rd.TextBaseline(lr), p[:n], color, false)
			}

			height += h

			p = strings.TrimLeft(p[n:], " ")
			if len(p) == 0 {
				break
			}
		}

		if !hasNL {
			break
		}

		if para == 0 {
			height += h * tipSpacer
		}

		s = rest
	}

	return width, height
}

// TooltipRect positions the tooltip below the widget, avoiding the pointer near the bottom.
func TooltipRect(ctx *Context) Rect {
	if ctx.tip.node == nil {
		return Rect{}
	}

	rd := CtxRenderer(ctx)
	textW, textH := rd.tooltipText(ctx, nil)
	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	width := int(textW + padX + 0.5)
	height := int(textH + padY + 0.5)

	scale := ctx.Scale()
	gap := 6 * scale
	offset := 0.2 * h
	x := int(float32(ctx.tip.x) - offset - padX)
	y := int(float32(NodeRect(ctx.tip.node).Ymax) + gap + offset)

	marginX, marginY := int(5*scale), int(7*scale)

	x = max(marginX, min(x, ctx.WinW-marginX-width))
	y = max(marginY, min(y, ctx.WinH-marginY-height))

	r := R(x, y, width, height)
	nearBottom := r.Ymax > ctx.WinH*3/4

	if nearBottom && r.Inside(ctx.tip.x, ctx.tip.y) {
		r.Translate(0, -int(3*h))
	}

	return r
}

func (rd *Renderer) drawTooltip(ctx *Context) {
	if !ctx.tip.shown || ctx.tip.node == nil || ctx.tip.node.Desc == "" {
		return
	}

	r := ctx.tip.rect
	rd.WidgetTooltipBack(r)
	rd.tooltipText(ctx, &r)
}

// Opening a popup invalidates only the tooltip rectangle, excluding its shadow margin.
func (ctx *Context) openPopupTooltip() {
	ctx.tip.serial++
	if ctx.tip.shown {
		ctx.tip.shown = false
		ctx.DirtyRect(ctx.tip.rect)
	}
}

// tooltipDamage dirties the shown tooltip's rect with its shadow margin.
func (ctx *Context) tooltipDamage() {
	r := ctx.tip.rect
	ctx.damageGrown(R(r.Xmin-12, r.Ymin-12, r.W()+24, r.H()+24), 0)
}
