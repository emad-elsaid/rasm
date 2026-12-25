// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"slices"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Split allocates a row between two weighted panes.
type Split struct {
	flex.Flex
	tooltip.Support
	resizable, dragging bool
	initial, start      float32
}

// New gives the left pane the fraction of width specified by Factor.
func New(left, right rasm.Widget, o Opt) *Split {
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}

	w := &Split{resizable: o.Resizable, initial: float32(f)}
	layout := flex.Opt{
		Opt: o.Opt, Join: o.Align, Gap: o.Spacing,
		DefaultItem: flex.Portion(1), Resolve: paneItem,
	}

	if o.Resizable {
		layout.GapUnits = 0.5
	}

	w.SetTooltip(o.Tooltip)
	w.Init(w, layout, []rasm.Widget{left, right})

	w.Padding = o.Padding
	w.SetSplit(float32(f))

	return w
}

func paneItem(_ *rasm.Renderer, _, _, _ *rasm.Base, item flex.Item) flex.Item {
	item.Collapsed = item.Grow <= 0

	return item
}

// WidgetInfo returns the split widget's class metadata.
func (w *Split) WidgetInfo() rasm.Metadata {
	if w.resizable {
		return rasm.Metadata{
			Name:       "split",
			Flags:      rasm.ClsInteractive | rasm.ClsDrags,
			Cursor:     input.CursorEW,
			DragCursor: input.CursorEW,
		}
	}

	return rasm.Metadata{Name: "split"}
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	if len(w.Kids) < 2 {
		return 0
	}

	left, right := w.Item(w.Kids[0]).Grow, w.Item(w.Kids[1]).Grow
	if left+right <= 0 {
		return 0
	}

	return left / (left + right)
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	f = min(1, max(0, f))
	if len(w.Kids) > 0 {
		w.SetItem(w.Kids[0], flex.Portion(f))
	}

	if len(w.Kids) > 1 {
		w.SetItem(w.Kids[1], flex.Portion(1-f))
	}
}

// Hit reserves only the gap for resizing.
func (w *Split) Hit(x, y int) *rasm.Base {
	for _, child := range slices.Backward(w.Kids) {
		if hit := rasm.Hit(child, x, y); hit != nil {
			return hit
		}
	}

	if w.EventsEnabled() || w.TouchDragAt(x, y) {
		return &w.Base
	}

	return nil
}

// TouchDragAt leaves swipes outside the divider available for scrolling.
func (w *Split) TouchDragAt(x, _ int) bool {
	left, width := w.gap()

	return x >= left && x < left+width
}

// Draw marks the draggable gap between visible panes.
func (w *Split) Draw(rd *rasm.Renderer) {
	left, width := w.gap()
	if width <= 0 {
		return
	}

	x, y := left+width/2, w.Y+w.H/2
	color := colors.RGBAAlpha(rd.Theme.Text, 0.22)

	if w.Hovered() || w.Pressed() {
		color = colors.RGBA(rd.Theme.Progress.Item)
		rd.FillF(
			float32(left),
			float32(w.Y),
			float32(width),
			float32(w.H),
			colors.RGBAAlpha(rd.Theme.Progress.Item, 0.18),
		)
	}

	rd.FillF(float32(x), float32(w.Y), 1, float32(w.H), color)
	rd.FillF(float32(x-1), float32(y-rd.Unit()), 3, float32(2*rd.Unit()), color)
}

// Press remembers the pane ratio for dragging and cancellation.
func (w *Split) Press(e *input.Event) int {
	w.dragging = w.TouchDragAt(e.X, e.Y)

	if !w.dragging {
		return 0
	}

	w.start = w.Factor()

	return 1
}

// Drag keeps up to fourteen units of each pane visible.
func (w *Split) Drag(e *input.Event) int {
	if !w.dragging || len(w.Kids) < 2 {
		return 0
	}

	width := float32(max(1, w.Kids[0].W+w.Kids[1].W))
	minimum := min(0.45, float32(14*rasm.RendererOf(w).Unit())/width)
	w.SetSplit(max(minimum, min(1-minimum, w.start+float32(e.Dx)/width)))

	return 1
}

// Dbl restores the initial pane ratio.
func (w *Split) Dbl(e *input.Event) int {
	if w.Press(e) == 0 {
		return 0
	}

	w.start = w.initial
	w.SetSplit(w.initial)

	return 1
}

// Cancel restores the ratio from the start of the drag.
func (w *Split) Cancel() {
	if w.dragging {
		w.SetSplit(w.start)

		w.dragging = false
	}
}

// Release ends a divider drag without restoring the previous ratio.
func (w *Split) Release(*input.Event) int {
	if !w.dragging {
		return 0
	}

	w.dragging = false

	return 1
}

func (w *Split) gap() (int, int) {
	if !w.resizable || len(w.Kids) < 2 || !w.Kids[0].Visible() || !w.Kids[1].Visible() {
		return 0, 0
	}

	left := w.Kids[0].X + w.Kids[0].W

	return left, w.Kids[1].X - left
}
