// SPDX-License-Identifier: GPL-3.0-or-later

// Package reorderable stacks ordinary widgets with draggable grips.
package reorderable

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/vertical"
)

// Reorderable preserves child identity and commits a move only on drop.
type Reorderable struct {
	column.Column
	source, target *kit.Base
	onMove         func(int, int)
}

// New adds a left grip beside each visible child.
func New(o Opt, children ...kit.Widget) *Reorderable {
	return kit.InitStack(&Reorderable{onMove: o.OnMove}, o.StackOpt, children)
}

// WidgetInfo enables pointer capture for grip drags.
func (*Reorderable) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name: "reorderable", A11yRole: kit.RoleGroup,
		Flags: kit.ClsInteractive | kit.ClsDrags, DragCursor: kit.CursorMove,
	}
}

// Measure reserves one theme unit for the grips.
func (w *Reorderable) Measure(rd *kit.Renderer) (int, int) {
	width, height := w.Column.Measure(rd)

	return width + rd.Unit(), height
}

// Arrange lays out children to the right of the grip gutter.
func (w *Reorderable) Arrange(rd *kit.Renderer) {
	gutter := min(rd.Unit(), max(0, w.W-2*w.Padding))
	content := kit.Base{Kids: w.Kids, X: w.X + gutter, Y: w.Y, W: w.W - gutter, H: w.H}
	vertical.Arrange(rd, &content, &w.StackLayout)
}

// Draw marks the source and the destination edge in the gutter.
func (w *Reorderable) Draw(rd *kit.Renderer) {
	for _, c := range w.Kids {
		if !c.Visible() {
			continue
		}
		alpha := float32(0.55)
		if c == w.source {
			alpha = 1
		}
		rd.Icon(kit.IconsLookup("GRIP"), float32(c.X-rd.Unit()/2), float32(c.Y+c.H/2), nil, alpha, 0)
		if c == w.target && c != w.source && w.source != nil {
			y := c.Y
			if c.Y > w.source.Y {
				y += c.H - 2
			}
			rd.FillF(float32(c.X-rd.Unit()), float32(y), float32(rd.Unit()), 2, kit.RGBAAlpha(rd.Theme.Text, 1))
		}
	}
}

// Move shifts one child to its final index, ignoring unchanged or invalid positions.
func (w *Reorderable) Move(from, to int) {
	if from == to || min(from, to) < 0 || max(from, to) >= len(w.Kids) {
		return
	}
	c := w.Kids[from]
	if from < to {
		copy(w.Kids[from:to], w.Kids[from+1:to+1])
	} else {
		copy(w.Kids[to+1:from+1], w.Kids[to:from])
	}
	w.Kids[to] = c
	w.Relayout()
	kit.Invalidate(w)
	if w.onMove != nil {
		w.onMove(from, to)
	}
}

// Press starts a drag only inside a grip.
func (w *Reorderable) Press(e *kit.InputEvent) int {
	c := w.childAt(e)
	if c == nil || e.X >= c.X || e.X < w.X+w.Padding {
		return 0
	}
	w.source, w.target = c, c
	kit.Invalidate(w)

	return 1
}

// Drag previews the final position without mutating child order.
func (w *Reorderable) Drag(e *kit.InputEvent) int {
	if w.source == nil {
		return 0
	}
	w.target = w.childAt(e)
	kit.Invalidate(w)

	return 1
}

// Release commits a drop over a visible child or its grip.
func (w *Reorderable) Release(e *kit.InputEvent) int {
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
	kit.Invalidate(w)
}

func (w *Reorderable) childAt(e *kit.InputEvent) *kit.Base {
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
