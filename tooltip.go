// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

type tooltip struct {
	content *overlayLines
	node    *Base
	x, y    int
	serial  int
	shown   bool
	rect    image.Rectangle
}

func (t *tooltip) forget(ctx *Context, subtree *Base) {
	if t.node != nil && t.node.IsWithin(subtree) {
		if t.shown && t.rect.Dx() > 0 && t.rect.Dy() > 0 {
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

// TooltipRect positions the tooltip below the widget, avoiding the pointer near the bottom.
func TooltipRect(ctx *Context) image.Rectangle {
	if ctx.tip.node == nil {
		return image.Rectangle{}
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
	y := int(float32(NodeRect(ctx.tip.node).Max.Y) + gap + offset)

	marginX, marginY := int(5*scale), int(7*scale)

	x = max(marginX, min(x, ctx.WinW-marginX-width))
	y = max(marginY, min(y, ctx.WinH-marginY-height))

	r := Pixels(x, y, width, height)
	nearBottom := r.Max.Y > ctx.WinH*3/4

	if nearBottom && image.Pt(ctx.tip.x, ctx.tip.y).In(r) {
		r = r.Sub(image.Pt(0, int(3*h)))
	}

	return r
}

func (t *tooltip) description() string {
	if t.node == nil {
		return ""
	}

	return t.node.Desc
}
