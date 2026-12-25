// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"time"
)

// MotionVars configures playback, interpolation and callbacks for a motion.
type MotionVars struct {
	Duration    time.Duration // defaults to 500 ms
	Delay       time.Duration // time before it starts (negative: partway in)
	Repeat      int           // -1 forever; else at most MaxMotionRepeat
	RepeatDelay time.Duration
	Yoyo        bool
	TimeScale   float64 // 1
	Paused      bool    // made paused
	Reversed    bool
	Ease        Ease
	Kind        int // MotionTweenKind / MotionSpringKind / MotionInertiaKind
	Spring      Spring
	Inertia     Inertia
	Overwrite   int // OverwriteNone or OverwriteAuto
	Immediate   bool
	On          MotionFn
	Events      int
	Cleanup     func()
}

// Normalize clamps motion settings and reports whether the original time scale was finite.
func (v *MotionVars) Normalize() bool {
	ok := isFinite64(v.TimeScale)

	v.Duration = saneTime(v.Duration)
	v.RepeatDelay = saneTime(v.RepeatDelay)
	v.Repeat = max(-1, v.Repeat)

	if !ok || v.TimeScale <= 0 {
		v.TimeScale = 1.0
	}

	return ok
}
