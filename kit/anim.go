// The animation list: panel open/close easing and the class targets.
// Faithful port of kit/intern/kit_core.c's bk_anim_start/anim_step/
// BK_animating (Blender's ANIMATION_TIME and do_animate easing); custom
// node frames and touch flings keep frames coming through Animating.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"github.com/emad-elsaid/bui-go/kit/anim"
	"math"
	"sync/atomic"

	"github.com/emad-elsaid/bui-go/core"
)

const (
	maxAnim       = 32   // BK_MAX_ANIM
	animationTime = 0.30 // ANIMATION_TIME
)

var animationsOn atomic.Bool

func init() { animationsOn.Store(true) }

// SetAnimations is BK_set_animations.
func SetAnimations(on bool) {
	animationsOn.Store(on)
	anim.AnimSetReducedMotion(!on) // BK_set_animations pairs the two
}

// AnimationsEnabled is bk_animations_enabled.
func AnimationsEnabled() bool { return animationsOn.Load() }

func (ctx *Context) animationNow() float64 {
	if ctx.clock != nil {
		return ctx.clock()
	}
	return NowSeconds()
}

// SetAnimationClock sets this context's animation clock; nil restores kit time.
func (ctx *Context) SetAnimationClock(now func() float64) {
	if ctx == nil {
		return
	}
	oldNow := ctx.animationNow()
	ctx.clock = now
	newNow := ctx.animationNow()
	delta := newNow - oldNow
	for i := range ctx.AnimStart {
		ctx.AnimStart[i] += delta
	}
	ctx.AnimT += delta
}

func animTarget(n *Node) float32 {
	if c, ok := n.Widget.(Animator); ok {
		return c.AnimTarget()
	}
	if n.Flags&NFCollapsed != 0 {
		return 0
	}
	return 1
}

// AnimBegin is bk_anim_start.
func (ctx *Context) AnimBegin(n *Node) {
	if ctx == nil || !animationsOn.Load() {
		n.Anim = animTarget(n)
		return
	}
	now := ctx.animationNow()
	for i := range ctx.Anim {
		if ctx.Anim[i] == n {
			// already running: reverse from where it is
			ctx.AnimStart[i] = now
			ctx.AnimFrom[i] = n.Anim
			return
		}
	}
	if len(ctx.Anim) < maxAnim {
		if len(ctx.Anim) == 0 {
			ctx.AnimT = now
		}
		ctx.Anim = append(ctx.Anim, n)
		ctx.AnimStart = append(ctx.AnimStart, now)
		ctx.AnimFrom = append(ctx.AnimFrom, n.Anim)
		ctx.Request()
	}
}

// animStep is anim_step: do_animate's sqrt ease (or linear with a
// class time), then drop the finished entries.
func (ctx *Context) animStep() {
	if len(ctx.Anim) == 0 {
		return
	}
	now := ctx.animationNow()
	ctx.AnimT = now
	for i := len(ctx.Anim) - 1; i >= 0; i-- {
		n := ctx.Anim[i]
		target := animTarget(n)
		time := n.Meta.AnimTime
		fac := float32((now - ctx.AnimStart[i]) / pickTime(time))
		if time > 0 {
			fac = min(max(fac, 0), 1)
		} else {
			fac = min(float32(math.Sqrt(float64(max(fac, 0)))), 1)
		}
		if fac >= 1 {
			n.Anim = target
		} else {
			n.Anim = ctx.AnimFrom[i] + (target-ctx.AnimFrom[i])*fac
		}
		stale(n)      // its size follows `anim`
		Invalidate(n) // its pixels follow it, even when its rect stays
		if n.Anim == target {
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

func pickTime(t float64) float64 {
	if t > 0 {
		return t
	}
	return animationTime
}

// Animating is BK_animating: node animations, custom nodes' frames and a
// touch fling keep frames coming.
func (ctx *Context) Animating() bool {
	return len(ctx.Anim) > 0 || customAnimating(ctx) || ctx.touchAnimating() ||
		(!anim.AnimHostClock() && anim.AnimActive())
}

// AnimRunning is bk_anim_running: n is in the animation list.
func (ctx *Context) AnimRunning(n *Node) bool {
	for _, a := range ctx.Anim {
		if a == n {
			return true
		}
	}
	return false
}

// EvalNumber is BK_eval_number: a failed parse, a math error or a
// non-finite result is no number.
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
