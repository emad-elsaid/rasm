// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "math"

// Drag groups.
const (
	DragGroupToggle = 1
	DragGroupPanel  = 2
)

// StartDragToggle applies the same value to matching controls crossed during a drag.
func (ctx *Context) StartDragToggle(group, value int) {
	ctx.DtGroup = group
	ctx.DtValue = value
	ctx.DtActive = 1
	ctx.DtInitX, ctx.DtLastX = ctx.PointerX, ctx.PointerX
	ctx.DtInitY, ctx.DtLastY = ctx.PointerY, ctx.PointerY
}

func (ctx *Context) dragToggleApply(under *Base) int {
	if under == nil || under.Meta.DragGroup != ctx.DtGroup || !under.Enabled() {
		return 0
	}

	if under == ctx.Grab {
		return 0
	}

	if toggle, ok := under.Widget.(interface{ ApplyDragToggle(bool) bool }); ok {
		return Btoi(toggle.ApplyDragToggle(ctx.DtValue != 0))
	}

	value, ok := under.Widget.(scalarValue)
	if !ok || Btoi(value.ScalarValue() != 0) == ctx.DtValue {
		return 0
	}

	value.SetValue(float64(ctx.DtValue))

	return 1
}

// Sample every two pixels; panel drags always start at the press and keep its x coordinate.
func (ctx *Context) dragToggleSegment(x, y int) int {
	x0, y0 := ctx.DtLastX, ctx.DtLastY
	if ctx.DtGroup == DragGroupPanel {
		x0, y0 = ctx.DtInitX, ctx.DtInitY
		x = ctx.DtInitX
	}

	dx, dy := float64(x-x0), float64(y-y0)
	steps := max(int(math.Hypot(dx, dy)/2), 1)
	changed := 0

	for i := 0; i <= steps; i++ {
		sx := x0 + int(math.Round(float64(x-x0)*float64(i)/float64(steps)))
		sy := y0 + int(math.Round(float64(y-y0)*float64(i)/float64(steps)))

		changed |= ctx.dragToggleApply(ctx.hitAll(sx, sy))
	}

	ctx.DtLastX, ctx.DtLastY = x, y

	return changed
}
