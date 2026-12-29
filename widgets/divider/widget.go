// SPDX-License-Identifier: GPL-3.0-or-later

// Package divider provides a draggable handle between adjacent panes.
package divider

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Divider reports horizontal drags relative to the press position.
type Divider struct {
	rasm.Base
	tooltip.Support

	OnPress, OnReset func()
	OnDrag           func(int)
	active           bool
}

// Init binds the divider at its final address.
func (d *Divider) Init() {
	rasm.InitBase(d)
}

// Metadata reserves touch drags only over the handle.
func (*Divider) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:       "divider",
		Flags:      rasm.ClsInteractive | rasm.ClsDrags,
		Cursor:     input.CursorEW,
		DragCursor: input.CursorEW,
	}
}

// Layout requests a half-unit grip across the gap.
func (d *Divider) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return rd.LayoutUnit() / 2, rd.LayoutUnit()
}

// Press lets the owner remember its initial position.
func (d *Divider) Press(*input.Event) int {
	d.active = true

	if d.OnPress != nil {
		d.OnPress()
	}

	return 1
}

// Drag reports the displacement from the press.
func (d *Divider) Drag(e *input.Event) int {
	if !d.active {
		return 0
	}

	if d.OnDrag != nil {
		d.OnDrag(e.Dx)
	}

	return 1
}

// Cancel restores the position at the start of the drag.
func (d *Divider) Cancel() {
	if !d.active {
		return
	}

	d.active = false
	if d.OnDrag != nil {
		d.OnDrag(0)
	}
}

// ForgetDrag drops the press when the divider leaves with its container.
func (d *Divider) ForgetDrag(subtree *rasm.Base) {
	if d.IsWithin(subtree) {
		d.active = false
	}
}

// Release finishes the drag at its current position.
func (d *Divider) Release(*input.Event) int {
	d.active = false

	return 1
}

// Dbl resets the divider and starts any subsequent drag from there.
func (d *Divider) Dbl(e *input.Event) int {
	if d.OnReset != nil {
		d.OnReset()
	}

	return d.Press(e)
}

// Draw keeps the grip inside the allocated row and gap.
func (d *Divider) Draw(rd *rasm.Renderer) {
	if rd.Bounds.W <= 0 || rd.Bounds.H <= 0 {
		return
	}

	color := colors.RGBAAlpha(rd.Theme.Text, 0.22)
	if d.Hovered() || d.Pressed() {
		color = colors.RGBA(rd.Theme.Progress.Item)
		rd.FillF(
			float32(rd.Bounds.X),
			float32(rd.Bounds.Y),
			float32(rd.Bounds.W),
			float32(rd.Bounds.H),
			colors.RGBAAlpha(rd.Theme.Progress.Item, 0.18),
		)
	}

	x := rd.Bounds.X + rd.Bounds.W/2
	width, height := min(3, rd.Bounds.W), min(2*rd.Unit(), rd.Bounds.H)
	rd.FillF(float32(x), float32(rd.Bounds.Y), 1, float32(rd.Bounds.H), color)
	rd.FillF(float32(x-width/2), float32(rd.Bounds.Y+(rd.Bounds.H-height)/2), float32(width), float32(height), color)
}
