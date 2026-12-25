// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"strings"

	"github.com/emad-elsaid/rasm/text"
)

// Tooltip gives an opt-in widget hover text and an accessible description.
type Tooltip struct {
	component
	text string
}

// TooltipText returns the current hover text.
func (t *Tooltip) TooltipText() string {
	return t.text
}

// SetTooltip updates the hover text. An empty string dismisses the tooltip.
func (t *Tooltip) SetTooltip(s string) {
	if t.text == s {
		return
	}

	t.text = s

	ctx := t.owner.Ctx()

	if ctx == nil || ctx.tip.node != t.owner || !ctx.tip.shown {
		return
	}

	ctx.HideTooltip()
	ctx.tip.show(ctx)
}

// TooltipOf returns the widget's hover text or an empty string if unsupported.
func TooltipOf(w Widget) string {
	if t, ok := BaseOf(w).owner().(interface{ TooltipText() string }); ok {
		return t.TooltipText()
	}

	return ""
}

type tooltipState struct {
	content *overlayLines
	node    *Base
	x, y    int
	serial  int
	shown   bool
	rect    image.Rectangle
}

func (t *tooltipState) forget(ctx *Context, subtree *Base) {
	if t.node != nil && t.node.IsWithin(subtree) {
		if t.shown && t.rect.Dx() > 0 && t.rect.Dy() > 0 {
			ctx.tooltipDamage()
		}

		*t = tooltipState{serial: t.serial + 1}
	}
}

func tooltipTarget(ctx *Context, x, y int) *Base {
	target := ctx.Hover

	var n *Base

	if target == nil {
		n = ctx.InspectAt(x, y)
	} else if len(target.Kids) > 0 {
		n = deepest(target, x, y)
	}

	for ; n != nil && n != target; n = n.Parent {
		if n.Meta.Flags&ClsInteractive != 0 {
			break
		}

		if TooltipOf(n) != "" {
			return n
		}
	}

	return target
}

func (t *tooltipState) arm(ctx *Context, x, y int) {
	t.serial++

	if !ctx.Host.CanSchedule() {
		return
	}

	target := tooltipTarget(ctx, x, y)
	if TooltipOf(target) == "" {
		return
	}

	t.node, t.x, t.y = target, x, y

	serial := t.serial

	ctx.Host.After(tooltipDelay, func() {
		if serial == t.serial && tooltipTarget(ctx, x, y) == target {
			t.show(ctx)
		}
	})
}

func (t *tooltipState) show(ctx *Context) {
	if ctx.Grab != nil || t.shown || TooltipOf(t.node) == "" {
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
	textW, textH := tooltipText(rd, ctx, nil)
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

// tipWrapLen prefers line breaks and keeps whole graphemes together.
func tipWrapLen(rd *Renderer, s string, maxw float32) int {
	if rd.TextWidth(s, false) <= maxw {
		return len(s)
	}

	if rd.measureText == nil {
		for end := range rd.TextLayout(s, false).Wrap(maxw) {
			return end
		}

		return len(s)
	}

	end, brk := fitMeasured(rd, s, maxw, false)
	if brk > 0 {
		return brk
	}

	if end == 0 {
		end, _ = text.StrCursorStepNextUTF8(s, 0)
	}

	return end
}

func tooltipValueColor(rd *Renderer) [4]uint8 {
	var value [4]uint8

	for i := range 3 {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}

	value[3] = 255

	return value
}

// tooltipText measures wrapped text and draws it when r is provided.
func tooltipText(rd *Renderer, ctx *Context, r *image.Rectangle) (width, height float32) {
	if ctx.tip.content == nil {
		ctx.tip.content = new(overlayLines)
	}

	content := ctx.tip.content
	index := 0
	s := TooltipOf(ctx.tip.node)
	direction := rd.TextDirection

	defer func() { rd.TextDirection = direction }()

	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	wrap := max(h, min(tipMaxWidth*ctx.Scale(), float32(ctx.WinW)-padX))

	color := rd.Theme.Tooltip.Text

	para := 0
	for p := range strings.SplitSeq(s, "\n") {
		if para == 1 {
			height += h * tipSpacer

			color = tooltipValueColor(rd)
		}

		para++

		rd.TextDirection = direction

		if run := rd.TextLayout(p, false); run != nil {
			rd.TextDirection = run.Direction()
		}

		for {
			n := tipWrapLen(rd, p, wrap)

			line := content.line(index)
			index++

			width = max(width, line.Width(rd, p[:n]))

			if r != nil {
				y := float32(r.Min.Y) + 0.5*padY + height
				lr := Pixels(r.Min.X, int(y), r.Dx(), int(h))

				line.tooltip(rd, lr, p[:n], color, padX)
			}

			height += h

			p = strings.TrimLeft(p[n:], " ")
			if len(p) == 0 {
				break
			}
		}
	}

	content.trim(index)

	return width, height
}

func drawTooltip(rd *Renderer, ctx *Context) {
	if !ctx.tip.shown || TooltipOf(ctx.tip.node) == "" {
		return
	}

	r := ctx.tip.rect
	rd.WidgetTooltipBack(r)
	tooltipText(rd, ctx, &r)
}
