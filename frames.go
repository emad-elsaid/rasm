// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"time"
)

// Framer updates widget state after layout on first display, resize and request.
type Framer interface {
	Frame()
}

type frameState struct {
	wantFrame    bool
	wakeAt       time.Duration
	lastW, lastH int
}

// RequestFrame schedules a frame after delay, or immediately for nonpositive delays.
func (n *Base) RequestFrame(delay time.Duration) {
	c := n.frame
	if c == nil {
		return
	}

	ctx := n.Ctx()

	if delay <= 0 {
		c.wantFrame = true

		if ctx != nil {
			ctx.Request()
		}

		return
	}

	now := ctx.Now()
	at := now + min(delay, math.MaxInt64-now)

	if c.wakeAt == 0 || at < c.wakeAt {
		c.wakeAt = at
	}

	if ctx != nil {
		ctx.armTimer()
	}
}

func (ctx *Context) frameNodes() []*Base {
	var (
		nodes []*Base
		walk  func(*Base)
	)

	walk = func(n *Base) {
		if n == nil {
			return
		}

		if n.frame != nil {
			nodes = append(nodes, n)
		}

		for _, child := range n.Kids {
			walk(child)
		}
	}
	walk(ctx.Root)
	walk(ctx.Header())

	for _, popup := range ctx.Popups {
		walk(popup)
	}

	return nodes
}

func frameLive(n *Base, ctx *Context) bool {
	return n.W > 0 && n.H > 0 && n.Ctx() == ctx && n.AnimationVisible()
}

func (ctx *Context) nextFrameWake() time.Duration {
	var due time.Duration

	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wakeAt > 0 && n.Ctx() == ctx && (due == 0 || c.wakeAt < due) {
			due = c.wakeAt
		}
	}

	return due
}

func (ctx *Context) wakeFrames() bool {
	redraw := false

	now := ctx.wakeLimit()
	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wakeAt > 0 && c.wakeAt <= now && n.Ctx() == ctx {
			c.wakeAt = 0
			c.wantFrame = true
			redraw = true
		}
	}

	return redraw
}

func (ctx *Context) wakeLimit() time.Duration {
	now := ctx.Now()

	return now + min(2*time.Millisecond, math.MaxInt64-now)
}

// updateFrames runs requested frames and refreshes new or resized widgets.
func (ctx *Context) updateFrames() {
	now := ctx.wakeLimit()

	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c == nil {
			continue // freed by an earlier Frame callback
		}

		if !frameLive(n, ctx) {
			continue
		}

		if c.wakeAt > 0 && c.wakeAt <= now {
			c.wakeAt = 0
			c.wantFrame = true
		}

		if !c.wantFrame && c.lastW == n.W && c.lastH == n.H {
			continue
		}

		c.wantFrame = false
		c.lastW, c.lastH = n.W, n.H

		if f, ok := n.Widget.(Framer); ok {
			f.Frame()
		}
	}
}

func (ctx *Context) framesPending() bool {
	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wantFrame && frameLive(n, ctx) {
			return true
		}
	}

	return false
}
