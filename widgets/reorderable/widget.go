// SPDX-License-Identifier: GPL-3.0-or-later

// Package reorderable stacks ordinary widgets with draggable grips.
package reorderable

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Reorderable preserves child identity and commits a move only on drop.
type Reorderable struct {
	column.Column
	source, target *rasm.Base
	dragY, grabY   int
	onMove         func(int, int)
}

type gripAlpha *rasm.Base

// New adds a left grip beside each visible child.
func New(o Opt, children ...rasm.Widget) *Reorderable {
	w := &Reorderable{onMove: o.OnMove}

	layout := flex.Opt{Opt: o.Opt, Join: o.Align, Gap: o.Spacing, Direction: flex.Column}
	w.Layout.InitFor(w, layout, children)

	w.Padding = o.Padding

	return w
}

// Init binds the column to the reorderable stack.
func (w *Reorderable) Init() {
	w.InitFor(w)
}

// WidgetInfo enables pointer capture for grip drags.
func (*Reorderable) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name: "reorderable", A11yRole: a11y.RoleGroup,
		Flags: rasm.ClsInteractive | rasm.ClsDrags, DragCursor: input.CursorMove,
	}
}

// Measure reserves one theme unit for the grips.
func (w *Reorderable) Measure(rd *rasm.Renderer) (width, height float32) {
	width, height = w.Column.Measure(rd)

	return width + rd.LayoutUnit(), height
}

// Arrange lays out children to the right of the grip gutter.
func (w *Reorderable) Arrange(rd *rasm.Renderer) {
	r := w.LayoutRect

	r.Xmin += min(rd.LayoutUnit(), max(0, r.W()-2*w.Inset(rd)))

	w.ArrangeIn(rd, r)
}

// DrawTree tracks the dragged child directly and slides its neighbors into place.
func (w *Reorderable) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	var front *rasm.Base

	for _, c := range w.Kids {
		if !c.Visible() {
			continue
		}

		if c == w.source || w.source == nil && rd.Ctx != nil && rd.Ctx.Overlay().Node.IsWithin(c) {
			front = c

			continue
		}

		w.drawChild(rd, c)
	}

	if front != nil {
		w.drawChild(rd, front)
	}
}

// Move shifts one child to its final index, ignoring unchanged or invalid positions.
func (w *Reorderable) Move(from, to int) {
	if from == to || min(from, to) < 0 || max(from, to) >= len(w.Kids) {
		return
	}

	w.Base.Move(w.Kids[from], to)
	w.Invalidate()

	if w.onMove != nil {
		w.onMove(from, to)
	}
}

// Press starts a drag only inside a grip.
func (w *Reorderable) Press(e *input.Event) int {
	c := w.childAt(e)
	left := scalar.IRound(w.LayoutRect.Xmin + w.Inset(rasm.RendererOf(w)))

	if c == nil || e.X >= c.X || e.X < left {
		return 0
	}

	w.source, w.target = c, c
	w.grabY, w.dragY = e.Y-c.Y, c.Y
	w.Invalidate()

	return 1
}

// Drag previews the final position without mutating child order.
func (w *Reorderable) Drag(e *input.Event) int {
	if w.source == nil {
		return 0
	}

	w.target = w.childAt(e)
	w.dragY = e.Y - w.grabY
	w.Invalidate()

	return 1
}

// Release commits a drop over a visible child or its grip.
func (w *Reorderable) Release(e *input.Event) int {
	if w.source == nil {
		return 0
	}

	from, to := slices.Index(w.Kids, w.source), slices.Index(w.Kids, w.childAt(e))
	w.Cancel()
	w.Move(from, to)

	return 1
}

// Cancel discards the preview.
func (w *Reorderable) Cancel() {
	w.source, w.target = nil, nil
	w.Invalidate()
}

// Detach releases the row's paint tracks and cancels a preview that depends on it.
func (w *Reorderable) Detach(child *rasm.Base) {
	w.Flex.Detach(child)
	w.ForgetTween(child)
	w.ForgetTween(gripAlpha(child))

	if child == w.source || child == w.target {
		w.Cancel()
	}
}

func (w *Reorderable) drawChild(rd *rasm.Renderer, c *rasm.Base) {
	y, alpha, timing := c.Y, float32(0.55), rd.Theme.Motion.Reorder
	if c == w.source {
		y = max(w.Y, min(w.dragY, w.Y+w.H-c.H))
		alpha, timing = 1, theme.Transition{}
	} else if w.source != nil && w.target != nil {
		step := w.source.LayoutRect.H() + w.Gap(rd, rd.SpaceY())
		switch {
		case c.Y > w.source.Y && c.Y <= w.target.Y:
			y = scalar.IRound(c.LayoutRect.Ymin - step)
		case c.Y < w.source.Y && c.Y >= w.target.Y:
			y = scalar.IRound(c.LayoutRect.Ymin + step)
		}
	}

	dy := w.Y + scalar.IRound(rd.Tween(c, float32(y-w.Y), timing)) - c.Y
	if dy != 0 {
		c.ShiftTree(0, dy)
		defer c.ShiftTree(0, -dy)
	}

	alpha = rd.Tween(gripAlpha(c), alpha, rd.Theme.Motion.Press)
	rd.Icon(icons.Grip(), float32(c.X-rd.Unit()/2), float32(c.Y+c.H/2), nil, alpha, 0)
	rasm.DrawTree(c, rd)
}

func (w *Reorderable) childAt(e *input.Event) *rasm.Base {
	if !w.Contains(e.X, e.Y) {
		return nil
	}

	for _, c := range w.Kids {
		if c.Visible() && e.Y >= c.Y && e.Y < c.Y+c.H {
			return c
		}
	}

	return nil
}
