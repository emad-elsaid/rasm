// SPDX-License-Identifier: GPL-3.0-or-later

// Package reorderable stacks ordinary widgets with draggable grips.
package reorderable

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// Reorderable preserves child identity and commits a move only on drop.
type Reorderable struct {
	column.Column

	source, target *rasm.Base
	dragY, grabY   int
	OnMove         func(int, int)
}

type gripAlpha *rasm.Base

// Init binds the column to the reorderable stack.
func (w *Reorderable) Init() {
	w.InitFor(w)
}

// Metadata enables pointer capture for grip drags.
func (*Reorderable) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name: "reorderable", A11yRole: a11y.RoleGroup,
		Flags: rasm.FlagInteractive | rasm.FlagTouchPress, DragCursor: input.CursorMove,
	}
}

// Layout reserves one theme unit for the grips.
func (w *Reorderable) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	width, height = w.Measure(rd, max(0, c.MaxWidth-rd.LayoutUnit()))

	return width + rd.LayoutUnit(), height
}

// Placed reserves the grip before fitting the row.
func (w *Reorderable) Placed(rd *rasm.Renderer) {
	r := w.LayoutRect

	r.Xmin += min(rd.LayoutUnit(), max(0, r.W()-2*w.Inset(rd)))

	w.ArrangeIn(rd, r)
}

// DrawTree tracks the dragged child directly and slides its neighbors into place.
func (w *Reorderable) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	var front *rasm.Base

	timing := rd.Theme.Motion.Reorder
	// Settle the stack so moving siblings cannot paint over the editor and handles.
	if rd.Ctx != nil && rd.Ctx.Focus.IsWithin(&w.Base) && rd.Ctx.IME.TextFocus() {
		timing = theme.Transition{}
	}

	for _, c := range w.ChildBases() {
		if !c.Visible() {
			continue
		}

		if c == w.source || w.source == nil && rd.Ctx != nil && rd.Ctx.Overlay().Node.IsWithin(c) {
			front = c

			continue
		}

		w.drawChild(rd, c, timing)
	}

	if front != nil {
		w.drawChild(rd, front, timing)
	}
}

// Move shifts one child to its final index, ignoring unchanged or invalid positions.
func (w *Reorderable) Move(from, to int) {
	if from == to || min(from, to) < 0 || max(from, to) >= w.ChildCount() {
		return
	}

	w.Column.Move(w.Child(from), to)
	w.Invalidate()

	if w.OnMove != nil {
		w.OnMove(from, to)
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

	from, to := w.ChildIndex(w.source), w.ChildIndex(w.childAt(e))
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

func (w *Reorderable) drawChild(rd *rasm.Renderer, c *rasm.Base, timing theme.Transition) {
	y, alpha := c.Y, float32(0.55)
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

	for _, c := range w.ChildBases() {
		if c.Visible() && e.Y >= c.Y && e.Y < c.Y+c.H {
			return c
		}
	}

	return nil
}
