// SPDX-License-Identifier: GPL-3.0-or-later

// Package disclosure groups widgets under a foldable text heading.
package disclosure

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
)

// Disclosure preserves its child column when the heading is closed.
type Disclosure struct {
	kit.Base
	kit.Caption
	state kit.Disclosure
	Body  *column.Column
}

// New stacks children below title, initially expanded unless configured otherwise.
func New(title string, o Opt, children ...kit.Widget) *Disclosure {
	w := &Disclosure{Body: column.New(column.Opt{}, children...)}
	kit.InitBase(w, &w.Caption, &w.state)
	o.Apply(w)
	w.Add(w.Body)
	w.SetText(title)
	w.SetCollapsed(o.Collapsed)
	if o.OnToggle != nil {
		kit.On(w, kit.Handlers{Toggle: o.OnToggle})
	}

	return w
}

// WidgetInfo exposes the heading as a collapsible group.
func (*Disclosure) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "disclosure", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsCollapsible}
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
func (w *Disclosure) Measure(rd *kit.Renderer) (int, int) {
	width := rd.Unit() + 2*rd.Pad() + kit.IRound(rd.TextWidth(w.Text, false))
	if w.IsCollapsed() {
		return width, rd.Unit()
	}
	bw, bh := kit.Natural(w.Body, rd)

	return max(width, bw), rd.Unit() + bh
}

// Arrange places the body below the heading.
func (w *Disclosure) Arrange(rd *kit.Renderer) {
	if !w.IsCollapsed() {
		kit.Arrange(w.Body, w.X, w.Y+rd.Unit(), w.W, max(0, w.H-rd.Unit()), rd)
	}
}

// Hit routes only heading clicks to the disclosure.
func (w *Disclosure) Hit(x, y int) *kit.Base {
	if y < w.Y+kit.RendererOf(w).Unit() {
		return &w.Base
	}

	return kit.Hit(w.Body, x, y)
}

// Press toggles the heading.
func (w *Disclosure) Press(*kit.InputEvent) int {
	return w.A11yDo(0, kit.A11yClick)
}

// Key toggles with Enter or Space and closes or opens with the horizontal arrows.
func (w *Disclosure) Key(e *kit.InputEvent) int {
	if e.Ly >= kit.RendererOf(w).Unit() {
		return 0
	}

	switch e.Keysym {
	case "Return", "KP_Enter", "space":
		return w.Press(e)
	case "Left":
		return w.A11yDo(0, kit.A11yCollapse)
	case "Right":
		return w.A11yDo(0, kit.A11yExpand)
	}

	return 0
}

// A11yDo emits the new open state once per user change.
func (w *Disclosure) A11yDo(_, action int) int {
	closed := w.IsCollapsed()

	switch action {
	case kit.A11yClick:
		closed = !closed
	case kit.A11yExpand, kit.A11yCollapse:
		closed = action == kit.A11yCollapse
	default:
		return 0
	}
	if closed != w.IsCollapsed() {
		w.SetCollapsed(closed)
		kit.Emit(w, kit.EvChange, nil, kit.Btof(!closed), 0)
	}

	return 1
}

// Draw paints the heading with a directional triangle.
func (w *Disclosure) Draw(rd *kit.Renderer) {
	state := 0
	if !w.IsCollapsed() {
		state |= kit.WsOpen
	}
	if !w.Enabled() {
		state |= kit.WsDisabled
	}
	x, y, u := float32(w.X), float32(w.Y), float32(rd.Unit())
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	rd.DrawWidget(&kit.WidgetSpec{
		Kind: kit.WidgetKindDisclosure, State: state, Text: w.Text, Color: [4]float32{0, 0, 0, -1},
		Rect: [4]float32{x, y, float32(w.W), u}, Aux: [4]float32{x + u/2},
		TextRect: [4]float32{x + u, y, max(1, float32(w.W)-u), u},
	})
	rd.ClipPop()
}
