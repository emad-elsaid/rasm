// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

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
