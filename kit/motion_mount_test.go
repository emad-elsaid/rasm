// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func requireMotionEngine(t testing.TB) {
	t.Helper()
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
}

func TestApplyTransition(t *testing.T) {
	t.Run("MotionSpringForms", func(t *testing.T) {
		requireMotionEngine(t)
		vars := anim.DefaultMotionVars()
		applyTransition(
			&vars,
			map[string]any{"type": "spring", "bounce": 0.5, "visual_duration": 600 * time.Millisecond},
			1,
		)
		require.Equal(t, anim.MotionSpringKind, vars.Kind)
		require.Equal(t, anim.SpringBounce(0.5, 600*time.Millisecond), vars.Spring, "bounce + visual_duration")

		vars = anim.DefaultMotionVars()
		applyTransition(
			&vars,
			map[string]any{
				"type":     "spring",
				"duration": 400 * time.Millisecond,
				"bounce":   0.5,
				"velocity": 1.0,
				"mass":     2.0,
			},
			1,
		)
		require.Equal(t, anim.SpringDuration(400*time.Millisecond, 0.5, 1.0, 2.0), vars.Spring, "duration + bounce")

		vars = anim.DefaultMotionVars()
		applyTransition(&vars, map[string]any{"type": "spring", "stiffness": 300, "damping": 20, "bounce": 0.9}, 1)
		require.InDelta(t, 300, vars.Spring.Stiffness, 1e-6, "explicit stiffness wins")
		require.InDelta(t, 20, vars.Spring.Damping, 1e-6)
	})

	t.Run("MotionBounceWithoutSpringTypeIsTween", func(t *testing.T) {
		vars := anim.DefaultMotionVars()
		applyTransition(&vars, map[string]any{"bounce": 0.5, "visual_duration": 600 * time.Millisecond}, 1)
		require.Equal(t, anim.MotionTweenKind, vars.Kind, "ui props are not physical")
	})
}

func TestMotionTrack(t *testing.T) {
	t.Run("MotionNumericKeyframesNotColor", func(t *testing.T) {
		tr, ok := motionTrack(anim.PropValue, nil, []float64{0, 1, 0.5})
		require.True(t, ok)
		require.Equal(t, 1, tr.N, "a numeric slice is keyframes, not a color")
		require.Equal(t, 3, tr.NKeys)
		require.Equal(t, []float32{0, 1, 0.5}, tr.Values)
	})

	t.Run("MotionFloat32Keyframes", func(t *testing.T) {
		tr, ok := motionTrack(anim.PropValue, nil, []float32{0, 1, 0.5})
		require.True(t, ok, "[]float32 is keyframes")
		require.Equal(t, 3, tr.NKeys)
		require.Equal(t, 1, tr.N)
	})

	t.Run("MotionTrackKeepsUnitAndRel", func(t *testing.T) {
		requireMotionEngine(t)
		tr, ok := motionTrack(anim.PropValue, nil, "+=2em")
		require.True(t, ok)
		require.Equal(t, anim.UnitEm, tr.Unit)
		require.Equal(t, []int8{1}, tr.Rel)
		_, ok = motionTrack(anim.PropValue, "1px", "2%")
		require.False(t, ok)
	})
}

func TestMotionEase(t *testing.T) {
	requireMotionEngine(t)
	e, ok := motionEase([]float64{0.25, 0.1, 0.35, 1})
	require.True(t, ok)
	require.Equal(t, anim.EaseBezier(0.25, 0.1, 0.35, 1), e)
	_, ok = motionEase("power1.out")
	require.True(t, ok)
}

func tickedValue(t *testing.T, start float64, m *Motion, at time.Duration) float64 {
	t.Helper()
	anim.Exit()
	t.Cleanup(anim.Exit)
	n := newTestScalar()
	n.Value = start
	mountMotion(n.BaseWidget(), m)
	anim.Tick(0)
	anim.Tick(at)

	return n.Value
}

func TestScalarTrack(t *testing.T) {
	requireMotionEngine(t)
	tr, ok := motionTrack(anim.PropX, 1, "3%")
	require.True(t, ok)
	require.Equal(t, anim.PropX, tr.Prop)
	require.Equal(t, 1, tr.N)
	require.Equal(t, 2, tr.NKeys)
	require.Equal(t, anim.UnitPercent, tr.Unit)
	require.Equal(t, []float32{1, 3}, tr.Values)
	require.Nil(t, tr.Rel)
}
