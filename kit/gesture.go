// Trackpad gestures: pinch (magnify) and rotate reach the view under
// the pointer, or an "events" node's raw binding first.
// Faithful port of kit_core.c's bk_gesture_target/in_gesture/BK_magnify/
// BK_rotate.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "strconv"

// Gesture kinds (BK_GESTURE_*).
const (
	GestureMagnify = 1
	GestureRotate  = 2
)

func (ctx *Context) gestureTarget(x, y int) *Node {
	t := ctx.pointerTarget(x, y)
	if t != nil {
		return t
	}
	if ctx.Modal != nil {
		return nil
	}
	return ctx.wheelTarget(x, y)
}

// inGesture is in_gesture.
func (ctx *Context) inGesture(target *Node, x, y, kind int, amount float32, mods int) int {
	if ctx.Modal != nil || amount == 0 {
		return 0
	}
	ctx.hideTooltip()
	r := 0
	for n := target; n != nil; n = n.Parent {
		if !n.Enabled() {
			continue
		}
		if n == target && n.Flags&NFEvents != 0 {
			ref := strconv.Itoa(mods) + " " + strconv.Itoa(kind) + " " + strconv.Itoa(x-n.X) + " " + strconv.Itoa(y-n.Y)
			Emit(n, EvGesture, ref, float64(amount), 0)
			r = 1
		}
		e := ctx.makeEvent(n, x, y, mods)
		if c, ok := n.Widget.(GestureHandler); ok {
			if c.Gesture(&e, kind, amount) != 0 {
				return 1
			}
		}
	}
	return r
}

// Magnify is BK_magnify: a pinch about x, y.
func (ctx *Context) Magnify(x, y int, delta float32, mods int) int {
	mods &= Shift | Ctrl | Alt
	t := ctx.gestureTarget(x, y)
	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureMagnify, delta, mods)
	})
}

// Rotate is BK_rotate: a trackpad turn about x, y.
func (ctx *Context) Rotate(x, y int, degrees float32, mods int) int {
	mods &= Shift | Ctrl | Alt
	t := ctx.gestureTarget(x, y)
	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureRotate, degrees, mods)
	})
}

// TooltipVisible is BK_tooltip_visible.
func (ctx *Context) TooltipVisible() bool { return ctx.TipShown != 0 }

// ModalActive is BK_modal_active.
func (ctx *Context) ModalActive() bool { return ctx.Modal != nil }
