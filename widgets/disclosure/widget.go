// SPDX-License-Identifier: GPL-3.0-or-later

// Package disclosure groups widgets under a foldable text heading.
package disclosure

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Disclosure preserves its child column when the heading is closed.
type Disclosure struct {
	rasm.Base

	Title     text.Text
	Content   []rasm.Widget
	OnToggle  func(bool)
	Collapsed bool
	Body      column.Column
}

// Init binds the disclosure at its final address.
func (w *Disclosure) Init() {
	if w.Widget() != nil {
		return
	}

	if w.Content != nil {
		w.Body.Content, w.Content = w.Content, nil
	}

	rasm.InitBase(w)
	w.Title.Meta.SetDecorative()

	w.Title.Meta.Overhang = 0.1 // Leave room for the filtered text shadow.
	w.SetCollapsed(w.Collapsed)
	rasm.On(w, rasm.Handlers{Toggle: func(open bool) {
		if w.OnToggle != nil {
			w.OnToggle(open)
		}
	}})
}

// ChildCount includes the body even when collapsed.
func (*Disclosure) ChildCount() int {
	return 2
}

// Child returns the body followed by the heading.
func (w *Disclosure) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Body
	case 1:
		return &w.Title
	}

	return nil
}

// TextValue returns the heading.
func (w *Disclosure) TextValue() string {
	return w.Title.String
}

// Metadata exposes the heading as a collapsible group.
func (*Disclosure) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "disclosure", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsCollapsible}
}

// IsCollapsed reports whether the body is hidden.
func (w *Disclosure) IsCollapsed() bool {
	return w.Collapsed
}

// SetCollapsed updates visibility without sending a user event.
func (w *Disclosure) SetCollapsed(on bool) {
	w.UpdateStyle(&w.Collapsed, on, true)
	w.Body.SetVisible(!on)
}

// Layout reserves one heading row plus the visible body.
func (w *Disclosure) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	u := rd.LayoutUnit()

	var tw, th float32

	if w.Title.Parent() == &w.Base && w.Title.Visible() {
		tw, th = rasm.NaturalAtWidth(&w.Title, rd, max(0, c.MaxWidth-u))
	}

	header := max(u, th)

	width, height = u+2*rd.LayoutPad()+tw, header

	if w.showsBody() {
		if c.MinWidth != c.MaxWidth {
			bw, bh := rasm.NaturalAtWidth(&w.Body, rd, c.MaxWidth)

			return max(width, bw), header + bh
		}

		body := c

		body.MinHeight = max(0, c.MinHeight-header)
		body.MaxHeight = max(0, c.MaxHeight-header)
		width, height = rasm.Layout(&w.Body, rd, body)
		rd.Position(&w.Body, 0, header)

		height += header
	}

	if w.Title.Parent() == &w.Base {
		cw, ch := c.Clamp(width, height)

		rasm.Layout(&w.Title, rd, rasm.Tight(max(0, cw-u), min(header, ch)))
		rd.Position(&w.Title, u, 0)
	}

	return width, height
}

// Hit routes only heading clicks to the disclosure.
func (w *Disclosure) Hit(x, y int) *rasm.Base {
	if y < w.Y+w.headingHeight() {
		return &w.Base
	}

	if !w.showsBody() {
		return nil
	}

	return rasm.Hit(&w.Body, x, y)
}

// Press toggles the heading.
func (w *Disclosure) Press(*input.Event) int {
	return w.A11yDo(0, a11y.Click)
}

// Key toggles with Enter or Space and closes or opens with the horizontal arrows.
func (w *Disclosure) Key(e *input.Event) int {
	if e.Ly >= w.headingHeight() {
		return 0
	}

	switch e.Keysym {
	case "Return", "KP_Enter", "space":
		return w.Press(e)
	case "Left":
		return w.A11yDo(0, a11y.Collapse)
	case "Right":
		return w.A11yDo(0, a11y.Expand)
	}

	return 0
}

// A11yDo emits the new open state once per user change.
func (w *Disclosure) A11yDo(_, action int) int {
	closed := w.IsCollapsed()

	switch action {
	case a11y.Click:
		closed = !closed
	case a11y.Expand, a11y.Collapse:
		closed = action == a11y.Collapse
	default:
		return 0
	}

	if closed != w.IsCollapsed() {
		w.SetCollapsed(closed)
		rasm.Emit(w, rasm.EvChange, nil, scalar.Btof(!closed), 0)
	}

	return 1
}

// DrawTree paints the heading with a directional triangle.
func (w *Disclosure) DrawTree(rd *rasm.Renderer) {
	col := rd.Theme.Text

	if !w.Enabled() {
		col.A /= 2
	}

	x, y, u := float32(w.X), float32(w.Y), float32(rd.Unit())
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	f := rd.Tween("heading", float32(scalar.Btoi(!w.IsCollapsed())), rd.Theme.Motion.Expansion)
	arrow := x + u/2
	center := y + float32(w.headingHeight())/2

	if f > 0 && f < 1 {
		rd.TurningTriangle(f, arrow, center, colors.RGBAAlpha(col, .8), 0)
	} else if arrow > 0 {
		icon := icons.DisclosureTriRight()
		if f == 1 {
			icon = icons.DisclosureTriDown()
		}

		rd.Icon(icon, arrow, center, &col, .8, 0)
	}

	rasm.DrawTree(&w.Title, rd)
	rd.ClipPop()

	if w.showsBody() {
		rasm.DrawTree(&w.Body, rd)
	}
}

func (w *Disclosure) headingHeight() int {
	if w.Title.Parent() == &w.Base && w.Title.Visible() {
		return w.Title.H
	}

	return rasm.RendererOf(w).Unit()
}

func (w *Disclosure) showsBody() bool {
	return !w.Collapsed && w.Body.Parent() == &w.Base
}
