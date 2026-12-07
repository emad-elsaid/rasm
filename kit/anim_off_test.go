//go:build noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnimOffFallbacks(t *testing.T) {
	require.False(t, AnimAvailable())

	var e Ease
	require.False(t, EaseParse("linear", &e))
	require.Equal(t, Ease{}, e)
	require.Equal(t, float32(0.3), EaseEval(&e, 0.3))
	require.Equal(t, Ease{}, EaseBezier(0, 0, 1, 1))
	require.False(t, EasePoints([][2]float32{{0, 0}, {1, 1}}, &e))
	require.False(t, EasePath("M0,0 C1,1 1,1 1,1", &e))
	require.False(t, EaseRegister("name", &e))

	s := SpringDefault()
	require.Equal(t, Spring{}, s)
	require.Equal(t, Spring{}, SpringBounce(1, 1))
	require.Equal(t, Spring{}, SpringDuration(1, 0, 0, 1))
	var pos, vel float32
	SpringEval(&s, 1, 9, 0.5, &pos, &vel)
	require.Equal(t, float32(9), pos)
	require.Zero(t, vel)
	require.Zero(t, SpringSettle(&s, 0, 1))
	require.Equal(t, Inertia{Velocity: 3}, InertiaDefault(3))

	require.Zero(t, AnimProp("x"))
	require.Empty(t, AnimPropName(PropX))
	var v [4]float32
	unit, rel := 1, 1
	require.Zero(t, AnimParseValue("10px", &v, &unit, &rel))
	require.Equal(t, UnitNone, unit)
	require.Equal(t, 0, rel)

	require.Equal(t, MotionVars{}, MotionVarsDefault())
	require.Zero(t, MotionClampRepeat(-1))
	require.True(t, MotionVarsCheck(&MotionVars{}))
	dur := 1.0
	var ease Ease
	MotionVarsMotionDefaults(3, false, &dur, &ease)
	require.Zero(t, dur)
	require.Equal(t, Ease{}, ease)

	freed := false
	vars := &MotionVars{Data: &struct{}{}, FreeData: func(any) { freed = true }}
	require.Nil(t, Tween(nil, nil, nil, vars))
	require.True(t, freed)
	freed = false
	vars = &MotionVars{Data: &struct{}{}, FreeData: func(any) { freed = true }}
	require.Nil(t, Timeline(vars))
	require.True(t, freed)

	require.Zero(t, TimelineAdd(nil, nil, ""))
	require.Zero(t, TimelineLabel(nil, "a", ""))
	freed = false
	require.Zero(t, TimelineCall(nil, func(*Motion, int, any) {}, &struct{}{}, func(any) { freed = true }, ""))
	require.True(t, freed)
	require.Equal(t, -1.0, TimelineLabelTime(nil, "a"))

	require.Equal(t, []float64{0, 0, 0}, StaggerOffsets(&Stagger{}, 3))
	require.Nil(t, StaggerOffsets(&Stagger{}, 0))

	var m Motion
	MotionPlay(&m)
	MotionPause(&m)
	MotionResume(&m)
	MotionReverse(&m)
	MotionRestart(&m)
	require.True(t, MotionSeek(&m, 1))
	require.True(t, MotionSetProgress(&m, 0.5))
	require.True(t, MotionSetTotalProgress(&m, 0.5))
	require.True(t, MotionSetTimeScale(&m, 2))
	MotionComplete(&m)
	MotionKill(&m)
	require.False(t, MotionIsActive(&m))
	require.False(t, MotionPaused(&m))
	require.False(t, MotionReversed(&m))
	require.Zero(t, MotionTime(&m))
	require.Zero(t, MotionTotalTime(&m))
	require.Zero(t, MotionDuration(&m))
	require.Zero(t, MotionTotalDuration(&m))
	require.Equal(t, 1.0, MotionProgress(&m))
	require.Equal(t, 1.0, MotionTimeScale(&m))
	require.Zero(t, MotionVelocity(&m, PropX))
	MotionRetain(&m)
	MotionRelease(&m)

	require.False(t, AnimTick(1))
	require.False(t, AnimActive())
	require.False(t, AnimReducedMotion())
	require.False(t, AnimHostClock())
	AnimSetReducedMotion(true)
	AnimSetTimeScale(2)
	AnimSetLagSmoothing(1, 1)
	AnimKillTarget(nil, -1)
	AnimSetHostClock(true)
	AnimSetClock(nil)
	AnimSetWake(nil, nil)
	AnimExit()

	require.False(t, AnimNodeHas(nil, PropX, 1))
}
