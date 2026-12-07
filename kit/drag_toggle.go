// The drag-toggle smear: dragging across buttons toggles each one the
// pointer crosses (Blender's drag_toggle_segment), panels included.
// Faithful port of kit/intern/kit_core.c's bk_start_drag_toggle/
// drag_toggle_apply/drag_toggle_segment; hit_all is the input's.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "math"

// Drag groups (DRAG_GROUP_*).
const (
	DragGroupToggle = 1
	DragGroupPanel  = 2
)

// StartDragToggle is bk_start_drag_toggle.
func (ctx *Context) StartDragToggle(group, value int) {
	ctx.DtGroup = group
	ctx.DtValue = value
	ctx.DtActive = 1
	ctx.DtInitX, ctx.DtLastX = ctx.PointerX, ctx.PointerX
	ctx.DtInitY, ctx.DtLastY = ctx.PointerY, ctx.PointerY
}

// dragToggleApply is drag_toggle_apply.
func (ctx *Context) dragToggleApply(under *Node) int {
	if under == nil || under.Class.DragGroup != ctx.DtGroup || !under.Enabled() ||
		under == ctx.Grab || boolInt(under.Value != 0) == ctx.DtValue {
		return 0
	}
	if under.Class.DragGroup == DragGroupPanel {
		if !ctx.AnimRunning(under) {
			if under.Flags&NFCollapsed != 0 {
				under.Anim = 0
			} else {
				under.Anim = 1
			}
		}
		if ctx.DtValue != 0 {
			under.Flags &^= NFCollapsed
		} else {
			under.Flags |= NFCollapsed
		}
		under.Value = float64(ctx.DtValue)
		ctx.animStart(under)
		relayout(under)
	} else {
		under.SetValue(float64(ctx.DtValue))
	}
	return 1
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// dragToggleSegment is drag_toggle_segment: sample the segment every
// 2 px through the regular hit test; panels run it from the press with
// x locked.
func (ctx *Context) dragToggleSegment(x, y int) int {
	x0, y0 := ctx.DtLastX, ctx.DtLastY
	if ctx.DtGroup == DragGroupPanel {
		x0, y0 = ctx.DtInitX, ctx.DtInitY
		x = ctx.DtInitX
	}
	dx, dy := float64(x-x0), float64(y-y0)
	steps := int(math.Hypot(dx, dy) / 2)
	if steps < 1 {
		steps = 1
	}
	changed := 0
	for i := 0; i <= steps; i++ {
		sx := x0 + int(round(float64(x-x0)*float64(i)/float64(steps)))
		sy := y0 + int(round(float64(y-y0)*float64(i)/float64(steps)))
		changed |= ctx.dragToggleApply(ctx.hitAll(sx, sy))
	}
	ctx.DtLastX, ctx.DtLastY = x, y
	return changed
}

func round(v float64) float64 {
	if v < 0 {
		return float64(int64(v - 0.5))
	}
	return float64(int64(v + 0.5))
}
