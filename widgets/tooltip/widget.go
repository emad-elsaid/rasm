// SPDX-License-Identifier: GPL-3.0-or-later

// Package tooltip displays delayed, non-interactive hover hints.
package tooltip

import (
	"image"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/textline"
)

// Text creates a wrapping hint with muted details, or nil for an empty string.
func Text(s string) rasm.Widget {
	if s == "" {
		return nil
	}

	line := textline.New(s)

	line.Wrap = true
	line.ParagraphStyle = paragraphStyle

	return line
}

func paragraphStyle(rd *rasm.Renderer, index int) ([4]uint8, float32) {
	if index == 0 {
		return rd.Theme.Tooltip.Text, 0
	}

	if index == 1 {
		return valueColor(rd), 0.3 * rd.LineHeight()
	}

	return valueColor(rd), 0
}

// Support lends a detached widget to a passive hover layer.
type Support struct {
	content *rasm.Base
	active  *Tooltip
}

// TooltipText returns the readable text of the configured hint.
func (s *Support) TooltipText() string {
	if !s.HasHoverOverlay() {
		return ""
	}

	return description(s.content)
}

// AccessibleDescription supplies a description or a fallback name.
func (s *Support) AccessibleDescription() string {
	return s.TooltipText()
}

// SetTooltip borrows a detached widget for each hover. Pass nil to clear it.
func (s *Support) SetTooltip(content rasm.Widget) {
	next := rasm.BaseOf(content)
	w := s.active

	if next != s.content && next != nil && (next.Parent != nil || next.Ctx() != nil) {
		return
	}

	s.content = next

	if w == nil {
		return
	}

	if next == nil {
		w.owner.Ctx().DismissHover()

		return
	}

	if w.Visible() {
		w.show()
	}
}

// HasHoverOverlay reports whether this widget has a hint to show.
func (s *Support) HasHoverOverlay() bool {
	if s.content == nil || s.content.Ctx() != nil {
		return false
	}

	return s.content.Parent == nil || s.active != nil && s.content.Parent == &s.active.Base
}

// HoverOverlay starts the delay unless the host requests immediate display.
func (s *Support) HoverOverlay(owner *rasm.Base, immediate bool) rasm.Widget {
	ctx := owner.Ctx()
	if !s.HasHoverOverlay() || ctx == nil || !immediate && !ctx.Host.CanSchedule() {
		return nil
	}

	w := New(nil)

	w.owner, w.source = owner, s
	s.active = w
	w.SetLayoutVisible(false)

	if immediate {
		w.show()

		if !w.Visible() {
			w.Free()

			return nil
		}
	} else {
		w.timer = ctx.Host.After(500*time.Millisecond, w.show)
	}

	return w
}

func description(n *rasm.Base) string {
	if n == nil || !n.Visible() {
		return ""
	}

	if l, ok := n.Widget.(interface{ LabelValue() string }); ok {
		if label := l.LabelValue(); label != "" {
			return label
		}
	}

	if field, ok := n.Widget.(interface{ InputStyle() (string, rune) }); ok {
		if placeholder, mask := field.InputStyle(); mask != 0 {
			return placeholder
		}
	}

	if t, ok := n.Widget.(interface{ DisplayText() string }); ok {
		if text := t.DisplayText(); text != "" {
			return text
		}
	}

	var parts []string

	for _, child := range n.Kids {
		if text := description(child); text != "" {
			parts = append(parts, text)
		}
	}

	return strings.Join(parts, "\n")
}

// Of returns the readable hint text on a widget, or an empty string if unsupported.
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

// Tooltip surrounds a single content widget with a passive hint surface.
type Tooltip struct {
	rasm.Base
	source   *Support
	owner    *rasm.Base
	timer    rasm.Timer
	borrowed *rasm.Base
	retained bool
}

// New creates a standalone preview that owns its content.
func New(content rasm.Widget) *Tooltip {
	w := &Tooltip{}
	rasm.InitBase(w)

	w.Reach = 12
	w.Add(content)

	return w
}

// WidgetInfo identifies the passive hint.
func (*Tooltip) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "tooltip", A11yRole: rasm.RoleTooltip}
}

// Destroy releases borrowed content and cancels any pending timer.
func (w *Tooltip) Destroy() {
	if w.timer != nil {
		w.timer.Stop()
	}

	if w.source != nil {
		w.source.active = nil
	}

	w.release()

	w.owner, w.source, w.timer = nil, nil, nil
}

// Measure reserves the child's natural size and the hint padding.
func (w *Tooltip) Measure(rd *rasm.Renderer) (float32, float32) {
	if len(w.Kids) == 0 {
		return 0, 0
	}

	h := rd.LineHeight()
	width, height := rasm.Natural(w.Kids[0], rd)
	limit := maxWidth(rd)
	ctx := w.Ctx()

	if w.owner != nil {
		ctx = w.owner.Ctx()
	}

	if ctx != nil && ctx.WinW > 0 {
		limit = min(limit, float32(ctx.WinW))
	}

	return min(limit, width+h*1.95), height + h*1.28
}

// Arrange fits the content inside the padded surface.
func (w *Tooltip) Arrange(rd *rasm.Renderer) {
	if len(w.Kids) == 0 {
		return
	}

	h := rd.LineHeight()
	x, y := h*0.975, h*0.64
	r := w.LayoutRect
	rasm.Arrange(w.Kids[0], r.Xmin+x, r.Ymin+y, max(0, r.W()-2*x), max(0, r.H()-2*y), rd)
}

// DrawTree clips content to the surface without clipping the shadow.
func (w *Tooltip) DrawTree(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	if r.Empty() || !rd.ClipVisible(r.Inset(-w.Reach)) {
		return
	}

	rd.DrawMenuBackground(&rd.Theme.Tooltip, r, rasm.CnrAll)
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	rasm.DrawKids(w, rd)
	rd.ClipPop()
}

func (w *Tooltip) release() {
	if w.borrowed != nil {
		w.Remove(w.borrowed)

		w.borrowed.Retained = w.retained
		w.borrowed = nil
	}
}

func (w *Tooltip) borrow() bool {
	child := w.source.content
	if child == w.borrowed && child != nil && child.Parent == &w.Base {
		return true
	}

	w.release()

	if child == nil || child.Parent != nil || child.Ctx() != nil || !w.Add(child) {
		return false
	}

	w.borrowed, w.retained = child, child.Retained
	child.Retained = true

	return true
}

func (w *Tooltip) show() {
	if w.owner == nil {
		return
	}

	ctx := w.owner.Ctx()
	if ctx == nil || ctx.Grab != nil {
		return
	}

	if ctx.HoverTarget() != w.owner || !w.borrow() {
		ctx.DismissHover()

		return
	}

	if w.timer != nil {
		w.timer.Stop()

		w.timer = nil
	}

	if w.Visible() {
		ctx.DirtyRect(rasm.NodeRect(w).Inset(-w.Reach))
	}

	rd := rasm.CtxRenderer(ctx)

	w.SetLayoutVisible(true)
	w.Stale()

	// Reused content can still be wrapped to an earlier window size.
	if w.borrowed.W > 0 {
		w.place(ctx, maxWidth(rd), float32(w.borrowed.H)+rd.LineHeight()*1.28)
		resetMeasurements(w.borrowed)
	}

	width, height := w.Measure(rd)
	w.place(ctx, width, height)

	// Detached children receive no frame callbacks to request remeasurement.
	resetMeasurements(w.borrowed)

	if _, wrapped := w.Measure(rd); int(wrapped+0.5) != w.H {
		w.place(ctx, width, wrapped)
	}

	ctx.DirtyRect(rasm.NodeRect(w).Inset(-w.Reach))
}

func maxWidth(rd *rasm.Renderer) float32 {
	return 600*rd.Scale() + rd.LineHeight()*1.95
}

func resetMeasurements(n *rasm.Base) {
	n.ResetMeasurement()

	for _, child := range n.Kids {
		resetMeasurements(child)
	}
}

func (w *Tooltip) place(ctx *rasm.Context, width, height float32) {
	r := bounds(ctx, w.owner, int(width+0.5), int(height+0.5))
	rasm.Arrange(w, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rasm.CtxRenderer(ctx))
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

func valueColor(rd *rasm.Renderer) [4]uint8 {
	var value [4]uint8

	for i := range 3 {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}

	value[3] = 255

	return value
}
