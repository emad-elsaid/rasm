// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func requireMotionEngine(t *testing.T) {
	t.Helper()
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
}

func TestMotionColorTrack(t *testing.T) {
	requireMotionEngine(t)
	m := &Motion{
		Initial: map[int]any{anim.PropColor: "#000000"},
		Animate: map[int]any{anim.PropColor: "#ffffff"},
	}
	tr, ok := motionTrack(anim.PropColor, m.Initial[anim.PropColor], m.Animate[anim.PropColor])
	require.True(t, ok)
	require.Equal(t, 4, tr.N)
	require.Equal(t, anim.UnitColor, tr.Unit)
	require.Equal(t, 2, tr.NKeys)
}

func TestMotionSpringForms(t *testing.T) {
	requireMotionEngine(t)
	vars := anim.DefaultMotionVars()
	applyTransition(&vars, map[string]any{"type": "spring", "bounce": 0.5, "visual_duration": 0.6}, 1)
	require.Equal(t, anim.MotionSpringKind, vars.Kind)
	require.Equal(t, anim.SpringBounce(0.5, 0.6), vars.Spring, "bounce + visual_duration")

	vars = anim.DefaultMotionVars()
	applyTransition(
		&vars,
		map[string]any{"type": "spring", "duration": 0.4, "bounce": 0.5, "velocity": 1.0, "mass": 2.0},
		1,
	)
	require.Equal(t, anim.SpringDuration(0.4, 0.5, 1.0, 2.0), vars.Spring, "duration + bounce")

	vars = anim.DefaultMotionVars()
	applyTransition(&vars, map[string]any{"type": "spring", "stiffness": 300, "damping": 20, "bounce": 0.9}, 1)
	require.InDelta(t, 300, vars.Spring.Stiffness, 1e-6, "explicit stiffness wins")
	require.InDelta(t, 20, vars.Spring.Damping, 1e-6)
}

func TestMotionKeyframeDefaults(t *testing.T) {
	requireMotionEngine(t)
	vars := anim.DefaultMotionVars()
	applyTransition(&vars, nil, 3)
	require.InDelta(t, 0.8, vars.Duration, 1e-6, "Motion's keyframe duration")
	applyTransition(&vars, map[string]any{"duration": 0.2}, 3)
	require.InDelta(t, 0.2, vars.Duration, 1e-6)
}

func TestMotionBounceWithoutSpringTypeIsTween(t *testing.T) {
	vars := anim.DefaultMotionVars()
	applyTransition(&vars, map[string]any{"bounce": 0.5, "visual_duration": 0.6}, 1)
	require.Equal(t, anim.MotionTweenKind, vars.Kind, "ui props are not physical")
}

func TestMotionNumericKeyframesNotColor(t *testing.T) {
	tr, ok := motionTrack(anim.PropValue, nil, []float64{0, 1, 0.5})
	require.True(t, ok)
	require.Equal(t, 1, tr.N, "a numeric slice is keyframes, not a color")
	require.Equal(t, 3, tr.NKeys)
	require.Equal(t, []float32{0, 1, 0.5}, tr.Values)
}

func TestMotionEaseForms(t *testing.T) {
	requireMotionEngine(t)
	e, ok := motionEase([]float64{0.25, 0.1, 0.35, 1})
	require.True(t, ok)
	require.Equal(t, anim.EaseBezier(0.25, 0.1, 0.35, 1), e)
	_, ok = motionEase("power1.out")
	require.True(t, ok)
}

func TestMotionFloat32Keyframes(t *testing.T) {
	tr, ok := motionTrack(anim.PropValue, nil, []float32{0, 1, 0.5})
	require.True(t, ok, "[]float32 is keyframes")
	require.Equal(t, 3, tr.NKeys)
	require.Equal(t, 1, tr.N)
}

func tickedValue(t *testing.T, start float64, m *Motion, at float64) float64 {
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

func TestMotionScalarTracks(t *testing.T) {
	requireMotionEngine(t)

	tests := []struct {
		name     string
		start    float64
		from, to any
		want     float64
	}{
		{"absolute", 5, nil, 10.0, 7.5},
		{"relative add", 5, nil, "+=10", 10},
		{"relative sub", 5, nil, "-=10", 0},
		{"px", 0, "0px", "10px", 5},
		{"percent", 0, "0%", "50%", 25},
		{"em", 0, "0em", "2em", 1},
		{"unitless start with unit", 0, 0.0, "8px", 4},
		{"mixed units rejected", 3, "0px", "50%", 3},
		{"mixed keyframes rejected", 3, nil, []any{"0px", "1em", "2px"}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Motion{
				Animate:    map[int]any{anim.PropValue: tt.to},
				Transition: map[string]any{"duration": 1.0, "ease": "linear"},
			}
			if tt.from != nil {
				m.Initial = map[int]any{anim.PropValue: tt.from}
			}
			require.InDelta(t, tt.want, tickedValue(t, tt.start, m, 0.5), 1e-4)
		})
	}
}

func TestMotionTrackKeepsUnitAndRel(t *testing.T) {
	requireMotionEngine(t)
	tr, ok := motionTrack(anim.PropValue, nil, "+=2em")
	require.True(t, ok)
	require.Equal(t, anim.UnitEm, tr.Unit)
	require.Equal(t, []int8{1}, tr.Rel)
	_, ok = motionTrack(anim.PropValue, "1px", "2%")
	require.False(t, ok)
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
