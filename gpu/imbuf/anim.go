// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"time"
)

// Anim steps through the cached frames of a GIF or animated WebP decoded once in memory.
type Anim struct {
	ib     *ImBuf
	index  int
	iw, ih int // intrinsic (header) size, before the fit
	frames int
}

// Size returns the decoded buffer size in bytes, excluding frames returned by Next.
func (a *Anim) Size() int {
	if a == nil || a.ib == nil {
		return 0
	}

	return a.ib.Size
}

// Next returns a caller-owned frame and its delay, wrapping after the last frame.
func (a *Anim) Next() (*ImBuf, time.Duration) {
	if a == nil || a.ib == nil || a.ib.Frames == 0 {
		return nil, 0
	}

	if a.index >= a.ib.Frames {
		a.index = 0
	}

	frame := extractFrame(a.ib, a.index)
	delay := a.ib.Delay(a.index)
	a.index++

	return frame, delay
}

// Info returns the animation dimensions in pixels, loop count and frame count.
func (a *Anim) Info() (w, h, loops, frames int) {
	if a == nil || a.ib == nil {
		return 0, 0, 0, 0
	}

	frames = a.frames
	if frames < 1 {
		frames = a.ib.Frames
	}

	return a.iw, a.ih, a.ib.Loops, frames
}

// Free releases the player's reference to the decoded frames.
func (a *Anim) Free() {
	if a != nil {
		a.ib = nil
		a.index = 0
	}
}
