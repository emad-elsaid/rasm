// SPDX-License-Identifier: GPL-3.0-or-later

// Package tooltip displays delayed, non-interactive hover hints.
package tooltip

import (
	"image"
	"image/color"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Support lends a detached widget to a passive hover layer.
type Support struct {
	Tooltip rasm.Widget
	active  *Tooltip
}

// Tooltip surrounds a single content widget with a passive hint surface.
type Tooltip struct {
	rasm.Base

	Content  rasm.Widget
	children rasm.ChildList
	source   *Support
	timer    rasm.Timer
	borrowed *rasm.Base
	retained bool
}

const shadowMargin = 12

// Text creates a wrapping hint with muted details, or nil for an empty string.
func Text(s string) rasm.Widget {
	if s == "" {
		return nil
	}

	line := rasm.Init(&text.Text{String: s, Wrap: true})

	line.ParagraphStyle = paragraphStyle

	return line
}

// Of returns the readable hint text on a widget, or an empty string if unsupported.
func Of(w rasm.Widget) string {
	if n := rasm.BaseOf(w); n != nil {
		if t, ok := n.Widget().(interface{ TooltipText() string }); ok {
			return t.TooltipText()
		}
	}

	return ""
}

// Show displays the current hint immediately for a headless host.
func Show(ctx *rasm.Context) {
	if layer := ctx.HoverLayer(); layer != nil {
		if w, ok := layer.Widget().(*Tooltip); ok && !w.Visible() {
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

// DrawBackground paints the shadow and flat surface shared by hover and drag hints.
func DrawBackground(rd *rasm.Renderer, r image.Rectangle) {
	style := rd.Theme.Tooltip

	style.NoEmboss = 1
	rd.ShadowRect(r, rd.WidgetRadius(&style))
	rd.Box(r, rasm.CnrAll, &style)
}

func paragraphStyle(rd *rasm.Renderer, index int) (color.NRGBA, float32) {
	if index == 0 {
		return rd.Theme.Tooltip.Text, 0
	}

	if index == 1 {
		return valueColor(rd), 0.3 * rd.LineHeight()
	}

	return valueColor(rd), 0
}

// TooltipText returns the readable text of the configured hint.
func (s *Support) TooltipText() string {
	n := rasm.InitWidget(s.Tooltip)
	if !available(n) {
		return ""
	}

	return description(n)
}

// AccessibleDescription supplies a description or a fallback name.
func (s *Support) AccessibleDescription() string {
	return s.TooltipText()
}

// SetTooltip borrows a detached widget for each hover. Pass nil to clear it.
func (s *Support) SetTooltip(content rasm.Widget) {
	next := rasm.InitWidget(content)
	w := s.active

	if next != nil && !available(next) {
		return
	}

	s.Tooltip = content

	if w == nil {
		return
	}

	if next == nil {
		w.dismiss()

		return
	}

	if w.Visible() {
		w.show()
	}
}

// HasHoverOverlay reports whether the hint is detached or already on this control.
func (s *Support) HasHoverOverlay() bool {
	n := rasm.BaseOf(s.Tooltip)

	return n != nil && (n.Parent() == nil && n.Ctx() == nil || s.active != nil && n.Parent() == &s.active.Base)
}

// HoverOverlay starts the delay unless the host requests immediate display.
func (s *Support) HoverOverlay(owner *rasm.Base, immediate bool) rasm.HoverLayer {
	ctx := owner.Ctx()
	if ctx == nil || !s.HasHoverOverlay() || !immediate && !ctx.Host.CanSchedule() {
		return nil
	}

	w := rasm.Init(&Tooltip{})

	w.source = s

	if immediate {
		if ctx.HoverTarget() != owner || !w.borrow() {
			return nil
		}
	} else {
		w.SetLayoutVisible(false)

		w.timer = ctx.Host.After(500*time.Millisecond, w.show)
	}

	s.active = w

	return w
}

// A shared hint remains readable while another control borrows it.
func available(n *rasm.Base) bool {
	if n == nil {
		return false
	}

	if n.Parent() == nil {
		return n.Ctx() == nil
	}

	layer := rasm.As[*Tooltip](n.ParentWidget())

	return layer != nil && layer.borrowed == n
}

func description(n *rasm.Base) string {
	if n == nil || !n.Visible() {
		return ""
	}

	if l, ok := n.Widget().(interface{ LabelValue() string }); ok {
		if label := l.LabelValue(); label != "" {
			return label
		}
	}

	if field, ok := n.Widget().(interface{ InputStyle() (string, rune) }); ok {
		if placeholder, mask := field.InputStyle(); mask != 0 {
			return placeholder
		}
	}

	if t, ok := n.Widget().(interface{ TextValue() string }); ok {
		if label := t.TextValue(); label != "" {
			return label
		}
	}

	var parts []string

	for _, child := range n.ChildBases() {
		if label := description(child); label != "" {
			parts = append(parts, label)
		}
	}

	return strings.Join(parts, "\n")
}

// Init binds the tooltip at its final address.
func (w *Tooltip) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, &w.children)

	if w.Content != nil {
		w.children.Add(w.Content)

		w.Content = nil
	}
}

// HoverMargin includes the drop shadow when the overlay disappears.
func (*Tooltip) HoverMargin() int {
	return shadowMargin
}

// Metadata identifies the passive hint.
func (*Tooltip) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "tooltip", A11yRole: a11y.RoleTooltip}
}

// Destroy releases borrowed content and cancels any pending timer.
func (w *Tooltip) Destroy() {
	if w.timer != nil {
		w.timer.Stop()
	}

	if w.source != nil && w.source.active == w {
		w.source.active = nil
	}

	w.release()

	w.source, w.timer = nil, nil
}

// Layout reserves the child's natural size and the hint padding.
func (w *Tooltip) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	content := w.ChildBase(0)
	if content == nil || content.Parent() != &w.Base {
		return 0, 0
	}

	h := rd.LineHeight()
	limit := maxWidth(rd)
	ctx := w.Ctx()

	if ctx != nil && ctx.WinW > 0 {
		limit = min(limit, float32(ctx.WinW))
	}

	available := limit
	if limits.MaxWidth > 0 {
		available, _ = limits.Clamp(limit, 0)
	}

	contentW, contentH := rasm.Layout(content, rd, rasm.Loose(max(0, available-h*1.95))).Preferred()

	width, height = min(limit, contentW+h*1.95), contentH+h*1.28

	cw, ch := limits.Clamp(width, height)
	rd.Place(rasm.Layout(content, rd, rasm.Tight(max(0, cw-h*1.95), max(0, ch-h*1.28))), h*0.975, h*0.64)

	return width, height
}

// DrawTree clips content to the surface without clipping the shadow.
func (w *Tooltip) DrawTree(rd *rasm.Renderer) {
	r := rd.Bounds.Pixels()
	if r.Empty() || !rd.ClipVisible(r.Inset(-shadowMargin)) {
		return
	}

	DrawBackground(rd, r)
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	rasm.DrawKids(w, rd)
	rd.ClipPop()
}

// Hit makes standalone previews passive even when the content is a control.
func (*Tooltip) Hit(_, _ int) *rasm.Base {
	return nil
}

// PlaceHover updates the floating surface after its owner and content change.
func (w *Tooltip) PlaceHover(rd *rasm.Renderer) {
	ctx := w.Ctx()
	if ctx == nil || w.borrowed == nil {
		return
	}

	if !w.borrow() {
		w.dismiss()

		return
	}

	old := rasm.NodeRect(w)

	if w.borrowed.Box().W > 0 && !ctx.Reflowing() {
		w.place(rd, maxWidth(rd), float32(w.borrowed.Box().H)+rd.LineHeight()*1.28)
		resetMeasurements(w.borrowed)
	}

	width, height := rasm.Layout(w, rd, rasm.Loose(0)).Preferred()
	w.place(rd, width, height)

	if w.borrowed.Box().W > 0 {
		resetMeasurements(w.borrowed)

		if _, wrapped := rasm.Layout(w, rd, rasm.Loose(0)).Preferred(); int(wrapped+0.5) != w.Box().H {
			w.place(rd, width, wrapped)
		}
	}

	if now := rasm.NodeRect(w); now != old {
		if !old.Empty() {
			ctx.DirtyRect(old.Inset(-shadowMargin))
		}

		ctx.DirtyRect(now.Inset(-shadowMargin))
	}
}

func (w *Tooltip) release() {
	if child := w.borrowed; child != nil {
		w.borrowed = nil
		child.Retained = w.retained
		w.children.Remove(child)
	}
}

func (w *Tooltip) borrow() bool {
	// Removing a hint can install another one during cleanup.
	for w.borrowed != nil {
		if w.borrowed == rasm.BaseOf(w.source.Tooltip) && w.borrowed.Parent() == &w.Base {
			return true
		}

		w.release()
	}

	if w.source == nil {
		return false
	}

	child := rasm.InitWidget(w.source.Tooltip)
	if child == nil || child.Parent() != nil || child.Ctx() != nil || !w.children.Add(child) {
		return false
	}

	w.borrowed, w.retained = child, child.Retained
	child.Retained = true

	w.Invalidate()

	return true
}

func (w *Tooltip) dismiss() {
	if ctx := w.Ctx(); ctx != nil && ctx.HoverLayer() == &w.Base {
		ctx.DismissHover()
	}
}

func (w *Tooltip) show() {
	ctx := w.Ctx()
	if ctx == nil {
		return
	}

	if ctx.Grab != nil || ctx.HoverTarget() != w.Parent() || !w.borrow() {
		w.dismiss()

		return
	}

	if w.timer != nil {
		w.timer.Stop()

		w.timer = nil
	}

	w.SetLayoutVisible(true)
	w.Relayout()
	w.PlaceHover(rasm.CtxRenderer(ctx))
	w.Invalidate()
}

func maxWidth(rd *rasm.Renderer) float32 {
	return 600*rd.Scale() + rd.LineHeight()*1.95
}

func resetMeasurements(n *rasm.Base) {
	n.ResetMeasurement()

	for _, child := range n.ChildBases() {
		resetMeasurements(child)
	}
}

func (w *Tooltip) place(rd *rasm.Renderer, width, height float32) {
	r := bounds(w.Ctx(), w.Parent(), int(width+0.5), int(height+0.5))
	rasm.Layout(w, rd, rasm.Tight(float32(r.Dx()), float32(r.Dy()))).At(rd, float32(r.Min.X), float32(r.Min.Y))
}

func bounds(ctx *rasm.Context, owner *rasm.Base, width, height int) image.Rectangle {
	h := rasm.CtxRenderer(ctx).LineHeight()
	scale := ctx.Scale()
	x := int(float32(ctx.PointerX) - 0.2*h - h*1.95)
	y := int(float32(rasm.NodeRect(owner).Max.Y) + 6*scale + 0.2*h)
	mx, my := min(int(5*scale), ctx.WinW/3), min(int(7*scale), ctx.WinH/3)

	width = min(width, ctx.WinW-2*mx)
	height = min(height, ctx.WinH-2*my)

	x = max(mx, min(x, ctx.WinW-mx-width))
	y = max(my, min(y, ctx.WinH-my-height))

	r := rasm.Pixels(x, y, width, height)

	if r.Max.Y > ctx.WinH*3/4 && image.Pt(ctx.PointerX, ctx.PointerY).In(r) {
		r = r.Sub(image.Pt(0, min(int(3*h), r.Min.Y-my)))
	}

	return r
}

func valueColor(rd *rasm.Renderer) color.NRGBA {
	ink, inner := rd.Theme.Tooltip.Text, rd.Theme.Tooltip.Inner
	mix := func(t, bg uint8) uint8 {
		return uint8(0.8*float32(t) + 0.2*float32(bg) + 0.5)
	}

	return color.NRGBA{mix(ink.R, inner.R), mix(ink.G, inner.G), mix(ink.B, inner.B), 255}
}
