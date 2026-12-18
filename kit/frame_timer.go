// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// armTimer schedules the context's shared frame timer.
func (ctx *Context) armTimer() {
	due := imageNextDue(ctx)
	if edit := activeEdit(ctx.Focus); edit != nil && edit.blinkT0 > 0 {
		if t := edit.TeNextToggle(); due == 0 || t < due {
			due = t // the caret's next blink
		}
	}

	if wake := ctx.nextFrameWake(); wake > 0 && (due == 0 || wake < due) {
		due = wake
	}
	if press := ctx.touchDue(); press > 0 && (due == 0 || press < due) {
		due = press // a finger held still: its long press
	}
	if due == 0 || !ctx.Host.CanSchedule() {
		ctx.timerDue = due

		return
	}
	if ctx.timerDue > 0 && ctx.timerDue <= due && ctx.timerDue > Now() {
		return // an earlier timer is pending: it re-arms for this one
	}
	ctx.timerDue = due
	ctx.Host.After(max(due-Now(), 0), ctx.frameTimer)
}

// frameTimer requests a redraw for widgets whose frame timer expired.
func (ctx *Context) frameTimer() {
	ctx.timerDue = 0
	ctx.touchTick()
	redraw := tickImages(ctx)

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
