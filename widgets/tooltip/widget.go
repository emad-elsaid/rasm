// SPDX-License-Identifier: GPL-3.0-or-later

// Package tooltip displays delayed, non-interactive hover hints.
package tooltip

import (
	"image"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/textline"
)

// Support gives a widget hover hints and an accessible description.
type Support struct {
	text   string
	active *Tooltip
}

// TooltipText returns the configured hover text.
func (s *Support) TooltipText() string {
	return s.text
}

// AccessibleDescription supplies a description or a fallback name.
func (s *Support) AccessibleDescription() string {
	return s.text
}

// SetTooltip updates the hint, clearing it when text is empty.
func (s *Support) SetTooltip(text string) {
	if s.text == text {
		return
	}

	s.text = text

	w := s.active

	if w == nil {
		return
	}

	if text == "" {
		w.owner.Ctx().DismissHover()

		return
	}

	w.text = text
	w.Stale()

	if w.Visible() {
		w.show()
	}
}

// HasHoverOverlay reports whether this widget has a hint to show.
func (s *Support) HasHoverOverlay() bool {
	return s.text != ""
}

// HoverOverlay starts the delay unless the host requests immediate display.
func (s *Support) HoverOverlay(owner *rasm.Base, immediate bool) rasm.Widget {
	ctx := owner.Ctx()
	if s.text == "" || ctx == nil || !immediate && !ctx.Host.CanSchedule() {
		return nil
	}

	if immediate && ctx.HoverTarget() != owner {
		return nil
	}

	w := New(s.text)

	w.owner, w.source = owner, s
	s.active = w

	if immediate {
		w.show()
	} else {
		w.SetLayoutVisible(false)

		w.timer = ctx.Host.After(500*time.Millisecond, w.show)
	}

	return w
}

// Of returns the hint on a widget, or an empty string if unsupported.
func Of(w rasm.Widget) string {
	if n := rasm.BaseOf(w); n != nil {
		if t, ok := n.Widget.(interface{ TooltipText() string }); ok {
			return t.TooltipText()
		}
	}

	return ""
}

// Show displays the current hint immediately for a headless host.
func Show(ctx *rasm.Context) {
	if layer := ctx.HoverLayer(); layer != nil {
		if w, ok := layer.Widget.(*Tooltip); ok && !w.Visible() {
			w.show()
		}

		return
	}

	ctx.StartHover(true)
}

// Rect returns the visible hint bounds, excluding the shadow.
func Rect(ctx *rasm.Context) image.Rectangle {
	if layer := ctx.HoverLayer(); layer != nil && layer.Visible() && rasm.Is[*Tooltip](layer) {
		return rasm.NodeRect(layer)
	}

	return image.Rectangle{}
}

// Visible reports whether the context is showing a hint.
func Visible(ctx *rasm.Context) bool {
	return !Rect(ctx).Empty()
}

// Tooltip wraps hint text and displays secondary paragraphs in muted ink.
type Tooltip struct {
	rasm.Base
	source   *Support
	owner    *rasm.Base
	timer    rasm.Timer
	heading  int
	measured int
	detail   [4]uint8
	text     string
}

// New creates a hint with a heading and optional newline-separated details.
func New(text string) *Tooltip {
	w := &Tooltip{text: text}
	rasm.InitBase(w)

	w.Reach = 12

	return w
}

// WidgetInfo identifies the passive hint.
func (*Tooltip) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "tooltip", A11yRole: rasm.RoleTooltip}
}

// Destroy releases the source and cancels any pending timer.
func (w *Tooltip) Destroy() {
	if w.timer != nil {
		w.timer.Stop()
	}

	if w.source != nil {
		w.source.active = nil
	}

	w.owner, w.source, w.timer = nil, nil, nil
}

// Measure wraps to the allocated width, using the window before first placement.
func (w *Tooltip) Measure(rd *rasm.Renderer) (float32, float32) {
	w.measured = w.W
	if w.owner != nil {
		w.measured = w.owner.Ctx().WinW
	} else if ctx := w.Ctx(); w.measured == 0 && ctx != nil {
		w.measured = ctx.WinW
	}

	wrap := 600 * rd.Scale()
	if w.measured > 0 {
		h := rd.LineHeight()

		wrap = max(h, min(wrap, float32(w.measured)-h*1.95))
	}

	return w.lines(rd, wrap)
}

// DrawTree clips wrapped captions to the background while preserving its shadow.
func (w *Tooltip) DrawTree(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	if r.Empty() || !rd.ClipVisible(r.Inset(-w.Reach)) {
		return
	}

	rd.DrawMenuBackground(&rd.Theme.Tooltip, r, rasm.CnrAll)
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	w.detail = valueColor(rd)
	for i, k := range w.Kids {
		line := rasm.As[*textline.TextLine](k)

		line.Ink = &rd.Theme.Tooltip.Text

		if i >= w.heading {
			line.Ink = &w.detail
		}

		rasm.DrawTree(line, rd)
	}
}

// Arrange places each line within the allocated width.
func (w *Tooltip) Arrange(rd *rasm.Renderer) {
	if w.owner == nil && w.W > 0 && w.W != w.measured {
		w.Measure(rd)
		w.Reflow()
	}

	h := rd.LineHeight()

	y := float32(w.Y) + 0.64*h
	o := flex.Opt{Direction: flex.Column, Gap: new(0)}
	flex.Arrange(rd, rasm.R(float32(w.X), y, float32(w.W), h*float32(w.heading)), o, w.Kids[:w.heading]...)

	if w.heading < len(w.Kids) {
		y += h * (float32(w.heading) + 0.3)
		flex.Arrange(
			rd,
			rasm.R(float32(w.X), y, float32(w.W), h*float32(len(w.Kids)-w.heading)),
			o,
			w.Kids[w.heading:]...)
	}
}

func (w *Tooltip) show() {
	if w.owner == nil {
		return
	}

	ctx := w.owner.Ctx()
	if ctx == nil || ctx.Grab != nil {
		return
	}

	if ctx.HoverLayer() == &w.Base && ctx.HoverTarget() != w.owner {
		ctx.DismissHover()

		return
	}

	if w.timer != nil {
		w.timer.Stop()

		w.timer = nil
	}

	if w.Visible() && w.W > 0 {
		ctx.DirtyRect(rasm.NodeRect(w).Inset(-w.Reach))
	}

	rd := rasm.CtxRenderer(ctx)
	width, height := w.Measure(rd)
	r := bounds(ctx, w.owner, int(width+0.5), int(height+0.5))
	w.SetLayoutVisible(true)
	rasm.Arrange(w, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)
	ctx.DirtyRect(r.Inset(-w.Reach))
}

func bounds(ctx *rasm.Context, owner *rasm.Base, width, height int) image.Rectangle {
	h := rasm.CtxRenderer(ctx).LineHeight()
	scale := ctx.Scale()
	x := int(float32(ctx.PointerX) - 0.2*h - h*1.95)
	y := int(float32(rasm.NodeRect(owner).Max.Y) + 6*scale + 0.2*h)
	mx, my := int(5*scale), int(7*scale)

	x = max(mx, min(x, ctx.WinW-mx-width))
	y = max(my, min(y, ctx.WinH-my-height))

	r := rasm.Pixels(x, y, width, height)

	if r.Max.Y > ctx.WinH*3/4 && image.Pt(ctx.PointerX, ctx.PointerY).In(r) {
		r = r.Sub(image.Pt(0, int(3*h)))
	}

	return r
}

func (w *Tooltip) lines(rd *rasm.Renderer, wrap float32) (float32, float32) {
	direction := rd.TextDirection
	defer func() { rd.TextDirection = direction }()

	h := rd.LineHeight()
	padX, padY := h*1.95, h*1.28

	width, height := float32(0), float32(0)
	index := 0

	w.heading = 0

	for p := range strings.SplitSeq(w.text, "\n") {
		if index > 0 && w.heading == 0 {
			height += h * 0.3

			w.heading = index
		}

		rd.TextDirection = direction
		if run := rd.TextLayout(p, false); run != nil {
			rd.TextDirection = run.Direction()
		}

		for {
			end := rd.WrapLen(p, wrap)

			if index == len(w.Kids) {
				w.Add(textline.New(""))
			}

			line := rasm.As[*textline.TextLine](w.Kids[index])

			line.Text = p[:end]
			width = max(width, line.Width(rd, line.Text))

			line.Inset, line.Direction = 0.5*padX, rd.TextDirection

			index++

			height += h

			p = strings.TrimLeft(p[end:], " ")

			if p == "" {
				break
			}
		}
	}

	if w.heading == 0 {
		w.heading = index
	}

	for len(w.Kids) > index {
		w.Kids[len(w.Kids)-1].Free()
	}

	return width + padX, height + padY
}

func valueColor(rd *rasm.Renderer) [4]uint8 {
	var value [4]uint8

	for i := range 3 {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}

	value[3] = 255

	return value
}
