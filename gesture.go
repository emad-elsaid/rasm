// SPDX-License-Identifier: GPL-3.0-or-later

// Raw gesture bindings receive input before the view under the pointer.

package rasm

import "strconv"

// Gesture kinds.
const (
	GestureMagnify = 1
	GestureRotate  = 2
)

func (ctx *Context) gestureTarget(x, y int) *Base {
	t := ctx.pointerTarget(x, y)
	if t != nil {
		return t
	}

	if ctx.Modal != nil {
		return nil
	}

	return ctx.wheelTarget(x, y)
}

func (ctx *Context) inGesture(target *Base, x, y, kind int, amount float32, mods int) int {
	if ctx.Modal != nil || amount == 0 {
		return 0
	}

	ctx.HideTooltip()

	r := 0

	for n := range target.Lineage() {
		if !n.Enabled() {
			continue
		}

		if n == target && n.EventsEnabled() {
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

// Magnify sends a pinch centered at (x, y) to the target and its ancestors.
func (ctx *Context) Magnify(x, y int, delta float32, mods int) int {
	mods &= Shift | Ctrl | Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureMagnify, delta, mods)
	})
}

// Rotate sends a trackpad rotation in degrees around (x, y).
func (ctx *Context) Rotate(x, y int, degrees float32, mods int) int {
	mods &= Shift | Ctrl | Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureRotate, degrees, mods)
	})
}

// TooltipVisible reports whether a tooltip is showing.
func (ctx *Context) TooltipVisible() bool {
	return ctx.tip.shown
}

// ModalActive reports whether a modal widget is active.
func (ctx *Context) ModalActive() bool {
	return ctx.Modal != nil
}
