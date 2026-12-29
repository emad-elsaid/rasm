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

func frameLive(n *Base, ctx *Context) bool {
	return n.Box().W > 0 && n.Box().H > 0 && n.Ctx() == ctx && !ctx.inputOnly(n) && n.AnimationVisible()
}

func framePending(n *Base) bool {
	c := n.frame

	return c.wantFrame || c.lastW != n.Box().W || c.lastH != n.Box().H
}
