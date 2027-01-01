// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"
)

// Framer updates widget state after layout on first display, resize and request.
type Framer interface {
	Frame()
}

type frameState struct {
	wantFrame    bool
	virtual      bool
	wakeAt       time.Time
	remaining    time.Duration
	lastW, lastH int
}

// FrameTime returns the animation clock sample for the current frame.
func FrameTime(ctx *Context) time.Time {
	if ctx == nil {
		return time.Time{}
	}

	return ctx.paintTime
}

func frameLive(n *Base, ctx *Context) bool {
	return n.W > 0 && n.H > 0 && n.Ctx() == ctx && !ctx.inputOnly(n) && n.AnimationVisible()
}

func framePending(n *Base) bool {
	c := n.frame

	return c.wantFrame || c.lastW != n.W || c.lastH != n.H
}
