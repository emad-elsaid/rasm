// SPDX-License-Identifier: GPL-3.0-or-later

// Package reorderable stacks ordinary widgets with draggable grips.
package reorderable

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// Reorderable preserves child identity and commits a move only on drop.
type Reorderable struct {
	column.Column

	source, target *rasm.Base
	OnMove         func(int, int)
}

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

	if w.source != nil && !w.source.Visible() || w.target != nil && !w.target.Visible() {
		w.Cancel()
	}
}

// DrawTree keeps rows in place and marks the prospective insertion edge.
func (w *Reorderable) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	for _, c := range w.ChildBases() {
		if !c.Visible() {
			continue
		}

		alpha := float32(0.55)
		if c == w.source {
			alpha = 1
		}

		alpha = rd.Tween(c, alpha, rd.Theme.Motion.Press)
		rd.Icon(icons.Grip(), float32(c.X-rd.Unit()/2), float32(c.Y+c.H/2), nil, alpha, 0)
	}

	rasm.DrawKids(w, rd)

	if w.target == nil || w.target == w.source {
		return
	}

	from, to := w.source.Y, w.target.Y
	if to > from {
		from += w.source.H
		to += w.target.H
	}

	lineY := rd.TweenFrom("insertion", float32(from-w.Y), float32(to-w.Y), rd.Theme.Motion.Reorder)
	y := float32(w.Y) + scalar.Clamp(lineY-1, 0, float32(max(0, w.H-2)))
	rd.Fill(float32(w.X), y, float32(w.W), 2, rd.Theme.Cursor)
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

	w.source = c
	w.Invalidate()

	return 1
}

// Drag previews the final position without mutating child order.
func (w *Reorderable) Drag(e *input.Event) int {
	if w.source == nil {
		return 0
	}

	w.target = w.childAt(e)
	if w.target == nil || w.target == w.source {
		w.ForgetTween("insertion")
	}

	w.Invalidate()

	return 1
}

// Release commits a drop over a visible child or its grip.
func (w *Reorderable) Release(e *input.Event) int {
	if w.source == nil {
		return 0
	}

	source := w.source
	w.Cancel()

	if source.Visible() {
		w.Move(w.ChildIndex(source), w.ChildIndex(w.childAt(e)))
	}

	return 1
}

// Cancel discards the preview.
func (w *Reorderable) Cancel() {
	w.source, w.target = nil, nil
	w.ForgetTween("insertion")
	w.Invalidate()
}

// Detach releases the row's paint tracks and cancels a preview that depends on it.
func (w *Reorderable) Detach(child *rasm.Base) {
	w.Flex.Detach(child)
	w.ForgetTween(child)

	if child == w.source || child == w.target {
		w.Cancel()
	}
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
