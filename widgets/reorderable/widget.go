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
		Flags: rasm.ClsInteractive | rasm.ClsDrags, DragCursor: input.CursorMove,
	}
}

// Layout reserves one theme unit for the grips.
func (w *Reorderable) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	l := w.Layouter

	l.Insets.Left += min(rd.LayoutUnit(), max(0, c.MaxWidth-2*w.Inset(rd)))

	return l.Layout(rd, c)
}

// DrawTree tracks the dragged child directly and slides its neighbors into place.
func (w *Reorderable) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	defer rd.ClipPop()

	var front *rasm.Base

	for _, c := range w.ChildBases() {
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
	left := scalar.IRound(w.Box().LayoutRect.Xmin + w.Inset(rasm.RendererOf(w)))

	if c == nil || e.X >= c.Box().X || e.X < left {
		return 0
	}

	w.source, w.target = c, c
	w.grabY, w.dragY = e.Y-c.Box().Y, c.Box().Y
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

func (w *Reorderable) drawChild(rd *rasm.Renderer, c *rasm.Base) {
	y, alpha, timing := c.Box().Y, float32(0.55), rd.Theme.Motion.Reorder
	if c == w.source {
		y = max(w.Box().Y, min(w.dragY, w.Box().Y+w.Box().H-c.Box().H))
		alpha, timing = 1, theme.Transition{}
	} else if w.source != nil && w.target != nil {
		step := w.source.Box().LayoutRect.H() + w.Gap(rd, rd.SpaceY())
		switch {
		case c.Box().Y > w.source.Box().Y && c.Box().Y <= w.target.Box().Y:
			y = scalar.IRound(c.Box().LayoutRect.Ymin - step)
		case c.Box().Y < w.source.Box().Y && c.Box().Y >= w.target.Box().Y:
			y = scalar.IRound(c.Box().LayoutRect.Ymin + step)
		}
	}

	dy := w.Box().Y + scalar.IRound(rd.Tween(c, float32(y-w.Box().Y), timing)) - c.Box().Y
	if dy != 0 {
		rd.Translate(0, dy)
		defer rd.Translate(0, -dy)
	}

	alpha = rd.Tween(gripAlpha(c), alpha, rd.Theme.Motion.Press)

	r := rasm.NodeRect(c).Add(rd.Offset())
	rd.Icon(icons.Grip(), float32(r.Min.X-rd.Unit()/2), float32(r.Min.Y+r.Dy()/2), nil, alpha, 0)
	rasm.DrawTree(c, rd)
}

func (w *Reorderable) childAt(e *input.Event) *rasm.Base {
	if !w.Contains(e.X, e.Y) {
		return nil
	}

	for _, c := range w.ChildBases() {
		if c.Visible() && e.Y >= c.Box().Y && e.Y < c.Box().Y+c.Box().H {
			return c
		}
	}

	return nil
}
