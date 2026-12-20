// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"slices"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm/anim"

	"github.com/emad-elsaid/rasm/core"
)

const animationTime = 300 * time.Millisecond

var animationsOn atomic.Bool

func init() {
	animationsOn.Store(true)
}

// SetAnimations toggles widget transitions and requests reduced motion when disabled.
func SetAnimations(on bool) {
	animationsOn.Store(on)
	anim.SetReducedMotion(!on)
}

// AnimationsEnabled reports whether widget transitions are enabled.
func AnimationsEnabled() bool {
	return animationsOn.Load()
}

type virtualHost interface{ UIClock() time.Duration }

func (ctx *Context) virtualTime() bool {
	_, ok := ctx.Host.(virtualHost)

	return ok
}

// Now returns the host's virtual UI time or the process monotonic clock.
func (ctx *Context) Now() time.Duration {
	if ctx != nil {
		if host, ok := ctx.Host.(virtualHost); ok {
			return host.UIClock()
		}
	}

	return Now()
}

func (ctx *Context) animationNow() time.Duration {
	if ctx.clock != nil {
		return ctx.clock()
	}

	return ctx.Now()
}

// SetAnimationClock overrides transition timing; nil restores the context's UI clock.
func (ctx *Context) SetAnimationClock(now func() time.Duration) {
	if ctx == nil {
		return
	}
	oldNow := ctx.animationNow()
	ctx.clock = now
	newNow := ctx.animationNow()

	delta := newNow - oldNow

	ctx.clockOffset += delta
	for i := range ctx.AnimStart {
		ctx.AnimStart[i] += delta
	}
	ctx.AnimT += delta
}

// AnimationProgress stores the eased fraction of a widget transition.
type AnimationProgress struct{ Anim float32 }

func (a *AnimationProgress) progress() *float32 {
	return &a.Anim
}

type transitioning interface{ progress() *float32 }

// AnimationVisible excludes hidden widgets and descendants of collapsed containers.
func (n *Base) AnimationVisible() bool {
	for p := range n.Lineage() {
		if !p.Visible() || (p.Meta.Flags&ClsCollapsible != 0 && p != n && collapsed(p)) {
			return false
		}
	}

	return true
}

func animTarget(n *Base) float32 {
	if c, ok := n.Widget.(Animator); ok {
		return c.AnimTarget()
	}
	if collapsed(n) {
		return 0
	}

	return 1
}

// AnimBegin starts a transition from the widget's current progress or jumps to its target when disabled.
func (ctx *Context) AnimBegin(widget Widget) {
	n := BaseOf(widget)
	a, ok := n.owner().(transitioning)
	if !ok {
		return
	}
	progress := a.progress()
	if ctx == nil || !animationsOn.Load() {
		*progress = animTarget(n)

		return
	}

	now := ctx.animationNow()
	for i := range ctx.Anim {
		if ctx.Anim[i] == n {
			// already running: reverse from where it is
			ctx.AnimStart[i] = now
			ctx.AnimFrom[i] = *progress

			return
		}
	}
	if len(ctx.Anim) == 0 {
		ctx.AnimT = now
	}
	ctx.Anim = append(ctx.Anim, n)
	ctx.AnimStart = append(ctx.AnimStart, now)
	ctx.AnimFrom = append(ctx.AnimFrom, *progress)
	ctx.Request()
}

// Use square-root easing unless the widget specifies a duration for linear playback.
func (ctx *Context) animStep() {
	now := ctx.animationNow()

	ctx.paintTime = now - ctx.clockOffset
	for n, bounds := range ctx.painting {
		ctx.add(ctx, bounds)
		delete(ctx.painting, n)
	}
	if len(ctx.Anim) == 0 {
		return
	}

	ctx.AnimT = now
	for i := len(ctx.Anim) - 1; i >= 0; i-- {
		n := ctx.Anim[i]
		progress := n.Widget.(transitioning).progress()
		target := animTarget(n)
		duration := pickTime(n.Meta.AnimTime)
		fac := float32(float64(now-ctx.AnimStart[i]) / float64(duration))
		if n.Meta.AnimTime > 0 {
			fac = min(max(fac, 0), 1)
		} else {
			fac = min(float32(math.Sqrt(float64(max(fac, 0)))), 1)
		}
		if fac >= 1 {
			*progress = target
		} else {
			*progress = ctx.AnimFrom[i] + (target-ctx.AnimFrom[i])*fac
		}
		n.Stale()     // its size follows `anim`
		Invalidate(n) // its pixels follow it, even when its rect stays
		if *progress == target {
			last := len(ctx.Anim) - 1
			ctx.Anim[i] = ctx.Anim[last]
			ctx.AnimStart[i] = ctx.AnimStart[last]
			ctx.AnimFrom[i] = ctx.AnimFrom[last]
			ctx.Anim = ctx.Anim[:last]
			ctx.AnimStart = ctx.AnimStart[:last]
			ctx.AnimFrom = ctx.AnimFrom[:last]
		}
	}
	ctx.LayoutDirty = true
}

func pickTime(t time.Duration) time.Duration {
	if t > 0 {
		return t
	}

	return animationTime
}

// Animating reports whether transitions, widget frames, flings or local playback need another frame.
func (ctx *Context) Animating() bool {
	return len(ctx.painting) > 0 || len(ctx.Anim) > 0 || ctx.framesPending() || ctx.touchAnimating() ||
		(ctx.Playback != nil && !ctx.Playback.HostClock() && ctx.Playback.Active())
}

// AnimRunning reports whether the widget has a transition in progress.
func (ctx *Context) AnimRunning(widget Widget) bool {
	n := BaseOf(widget)

	return slices.Contains(ctx.Anim, n)
}

// AnimationPlayer returns the owning context's player or a private clock until mounted.
func (n *Base) AnimationPlayer() *anim.Player {
	if ctx := n.Ctx(); ctx != nil && ctx.Playback != nil {
		return ctx.Playback
	}
	if n.detached == nil {
		n.detached = anim.NewPlayer()
	}

	return n.detached
}

func (ctx *Context) mountMotions(n *Base) {
	n.visuals = nil
	if n.detached != nil && ctx.Playback != nil {
		ctx.Playback.Adopt(n.detached)
		n.detached = nil
	}

	for _, child := range n.Kids {
		ctx.mountMotions(child)
	}
}

func (ctx *Context) stopTreeMotions(n *Base) {
	if ctx.Playback == nil {
		return
	}
	ctx.Playback.KillTarget(n, -1)

	for _, child := range n.Kids {
		ctx.stopTreeMotions(child)
	}
}

// EvalNumber evaluates an expression and reports success only for a finite result.
func EvalNumber(expr string) (float64, bool) {
	e, err := core.ParseExpr(expr, nil)
	if err != nil {
		return 0, false
	}
	v, status := e.Eval(nil)
	if status != core.EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}

	return v, true
}
