// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// armTimer schedules the context's shared frame timer.
func (ctx *Context) armTimer() {
	due := ctx.mediaDeadline()

	if wake := ctx.nextFrameWake(); wake > 0 && (due == 0 || wake < due) {
		due = wake
	}

	if press := ctx.touchDue(); press > 0 && (due == 0 || press < due) {
		due = press
	}

	if due == 0 || !ctx.Host.CanSchedule() {
		ctx.timerDue = due

		return
	}

	if ctx.timerDue > 0 && ctx.timerDue <= due && ctx.timerDue > ctx.Now() {
		return
	}

	ctx.timerDue = due
	ctx.Host.After(max(due-ctx.Now(), 0), ctx.frameTimer)
}

func (ctx *Context) mediaDeadline() time.Duration {
	if ctx.virtualTime() {
		return 0
	}

	due := imageNextDue(ctx)
	if edit := activeEdit(ctx.Focus); edit != nil && edit.blinkT0 > 0 {
		if t := edit.TeNextToggle(); due == 0 || t < due {
			due = t // the caret's next blink
		}
	}

	return due
}

// frameTimer requests a redraw for widgets whose frame timer expired.
func (ctx *Context) frameTimer() {
	ctx.timerDue = 0
	ctx.touchTick()

	redraw := !ctx.virtualTime() && tickImages(ctx)

	if ctx.wakeFrames() {
		redraw = true
	}

	if ctx.Focus != nil && activeEdit(ctx.Focus) != nil { // the caret blinks
		Invalidate(ctx.Focus)

		redraw = true
	}

	ctx.armTimer()

	if redraw {
		ctx.Request()
	}
}
