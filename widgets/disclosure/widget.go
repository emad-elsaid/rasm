// SPDX-License-Identifier: GPL-3.0-or-later

// Package disclosure groups widgets under a foldable text heading.
package disclosure

import (
	"image"

	"github.com/emad-elsaid/rasm"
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
	state   Fold
	Body    *column.Column
	caption *text.Text
}

// New stacks children below title, initially expanded unless configured otherwise.
func New(title string, o Opt, children ...rasm.Widget) *Disclosure {
	w := &Disclosure{Body: column.New(column.Opt{}, children...)}
	rasm.InitBase(w, &w.state)
	o.Apply(w)
	w.Add(w.Body)

	w.caption = text.New(title, text.Opt{CaptionOf: &w.Base})
	w.SetCollapsed(o.Collapsed)

	if o.OnToggle != nil {
		rasm.On(w, rasm.Handlers{Toggle: o.OnToggle})
	}

	return w
}

// DisplayText returns the heading.
func (w *Disclosure) DisplayText() string {
	return w.caption.Text
}

// SetText replaces the heading and requests layout.
func (w *Disclosure) SetText(s string) {
	w.caption.SetText(s)
}

// WidgetInfo exposes the heading as a collapsible group.
func (*Disclosure) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "disclosure", A11yRole: rasm.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsCollapsible}
}

// IsCollapsed reports whether the body is hidden.
func (w *Disclosure) IsCollapsed() bool {
	return w.state.IsCollapsed()
}

// SetCollapsed updates visibility without sending a user event.
func (w *Disclosure) SetCollapsed(on bool) {
	w.state.SetCollapsed(on)
	w.Body.SetVisible(!on)
}

// Measure reserves one heading row plus the visible body.
func (w *Disclosure) Measure(rd *rasm.Renderer) (float32, float32) {
	width := rd.LayoutUnit() + 2*rd.LayoutPad() + text.PlainWidth(rd, w.caption.Text)
	if w.IsCollapsed() {
		return width, rd.LayoutUnit()
	}

	bw, bh := rasm.Natural(w.Body, rd)

	return max(width, bw), rd.LayoutUnit() + bh
}

// Arrange places the body below the heading.
func (w *Disclosure) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)

	if !w.IsCollapsed() {
		r, u := w.LayoutRect, rd.LayoutUnit()
		rasm.Arrange(w.Body, r.Xmin, r.Ymin+u, r.W(), max(0, r.H()-u), rd)
	}
}

// Hit routes only heading clicks to the disclosure.
func (w *Disclosure) Hit(x, y int) *rasm.Base {
	if y < w.Y+rasm.RendererOf(w).Unit() {
		return &w.Base
	}

	return rasm.Hit(w.Body, x, y)
}

// Press toggles the heading.
func (w *Disclosure) Press(*input.Event) int {
	return w.A11yDo(0, rasm.A11yClick)
}

// Key toggles with Enter or Space and closes or opens with the horizontal arrows.
func (w *Disclosure) Key(e *input.Event) int {
	if e.Ly >= rasm.RendererOf(w).Unit() {
		return 0
	}

	switch e.Keysym {
	case "Return", "KP_Enter", "space":
		return w.Press(e)
	case "Left":
		return w.A11yDo(0, rasm.A11yCollapse)
	case "Right":
		return w.A11yDo(0, rasm.A11yExpand)
	}

	return 0
}

// A11yDo emits the new open state once per user change.
func (w *Disclosure) A11yDo(_, action int) int {
	closed := w.IsCollapsed()

	switch action {
	case rasm.A11yClick:
		closed = !closed
	case rasm.A11yExpand, rasm.A11yCollapse:
		closed = action == rasm.A11yCollapse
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
		col[3] /= 2
	}

	x, y, u := float32(w.X), float32(w.Y), float32(rd.Unit())
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	f := rd.Tween("heading", float32(scalar.Btoi(!w.IsCollapsed())), rd.Theme.Motion.Expansion)
	arrow := x + u/2

	if f > 0 && f < 1 {
		rd.TurningTriangle(f, arrow, y+u/2, colors.RGBAAlpha(col, .8), 0)
	} else if arrow > 0 {
		icon := icons.DisclosureTriRight()
		if f == 1 {
			icon = icons.DisclosureTriDown()
		}

		rd.Icon(icon, arrow, y+u/2, &col, .8, 0)
	}

	r := image.Rect(w.X, w.Y, w.X+w.W, w.Y+rd.Unit())
	w.caption.PaintAt(rd, x+u, rd.TextBaseline(r), w.caption.Text, col, false)
	rd.ClipPop()
	rasm.DrawTree(w.Body, rd)
}

// IsCollapsed reports whether content is folded.
func (v *Fold) IsCollapsed() bool {
	return v.Collapsed
}

// SetCollapsed hides or reveals collapsible content.
func (v *Fold) SetCollapsed(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Collapsed, on, true)
}

// Fold controls whether a panel or graph node shows its contents.
type Fold struct {
	Collapsed bool
	rasm.Binding
}
