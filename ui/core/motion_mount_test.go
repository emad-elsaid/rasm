//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func TestMotionColorTrack(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	m := &Motion{
		Initial: map[string]any{"color": "#000000"},
		Animate: map[string]any{"color": "#ffffff"},
	}
	tr, ok := motionTrack("color", m.Initial["color"], m.Animate["color"])
	require.True(t, ok)
	require.Equal(t, 4, tr.N)
	require.Equal(t, anim.UnitColor, tr.Unit)
	require.Equal(t, 2, tr.NKeys)
}

func TestMotionSpringForms(t *testing.T) {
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
	tr, ok := motionTrack("value", nil, []float64{0, 1, 0.5})
	require.True(t, ok)
	require.Equal(t, 1, tr.N, "a numeric slice is keyframes, not a color")
	require.Equal(t, 3, tr.NKeys)
	require.Equal(t, 3, givenKeys(map[string]any{"value": []float64{0, 1, 0.5}}))
}

func TestMotionEaseForms(t *testing.T) {
	e, ok := motionEase([]float64{0.25, 0.1, 0.35, 1})
	require.True(t, ok)
	require.Equal(t, anim.EaseBezier(0.25, 0.1, 0.35, 1), e)
	_, ok = motionEase("power1.out")
	require.True(t, ok)
}

func TestMotionFloat32Keyframes(t *testing.T) {
	tr, ok := motionTrack("value", nil, []float32{0, 1, 0.5})
	require.True(t, ok, "[]float32 is keyframes")
	require.Equal(t, 3, tr.NKeys)
	require.Equal(t, 1, tr.N)
}

func tickedValue(t *testing.T, start float64, m *Motion, at float64) float64 {
	t.Helper()
	n := kit.NewColumn().BaseWidget()
	n.Value = start
	mountMotion(n, m)
	anim.Tick(0)
	anim.Tick(at)

	return n.Value
}

func TestMotionScalarTracks(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	lin := map[string]any{"duration": 1.0, "ease": "linear"}

	tests := []struct {
		name  string
		start float64
		m     *Motion
		want  float64
	}{
		{"absolute", 5, &Motion{Animate: map[string]any{"value": 10.0}, Transition: lin}, 7.5},
		{"relative add", 5, &Motion{Animate: map[string]any{"value": "+=10"}, Transition: lin}, 10},
		{"relative sub", 5, &Motion{Animate: map[string]any{"value": "-=10"}, Transition: lin}, 0},
		{
			"px",
			0,
			&Motion{Initial: map[string]any{"value": "0px"}, Animate: map[string]any{"value": "10px"}, Transition: lin},
			5,
		},
		{
			"percent",
			0,
			&Motion{Initial: map[string]any{"value": "0%"}, Animate: map[string]any{"value": "50%"}, Transition: lin},
			25,
		},
		{
			"em",
			0,
			&Motion{Initial: map[string]any{"value": "0em"}, Animate: map[string]any{"value": "2em"}, Transition: lin},
			1,
		},
		{
			"unitless start with unit",
			0,
			&Motion{Initial: map[string]any{"value": 0.0}, Animate: map[string]any{"value": "8px"}, Transition: lin},
			4,
		},
		{
			"mixed units rejected",
			3,
			&Motion{Initial: map[string]any{"value": "0px"}, Animate: map[string]any{"value": "50%"}, Transition: lin},
			3,
		},
		{
			"mixed keyframes rejected",
			3,
			&Motion{Animate: map[string]any{"value": []any{"0px", "1em", "2px"}}, Transition: lin},
			3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.InDelta(t, tt.want, tickedValue(t, tt.start, tt.m, 0.5), 1e-4)
		})
	}
}

func TestMotionTrackKeepsUnitAndRel(t *testing.T) {
	tr, ok := motionTrack("value", nil, "+=2em")
	require.True(t, ok)
	require.Equal(t, anim.UnitEm, tr.Unit)
	require.Equal(t, []int8{1}, tr.Rel)
	_, ok = motionTrack("value", "1px", "2%")
	require.False(t, ok)
}

func TestScalarTrack(t *testing.T) {
	tr, ok := motionTrack("x", 1, "3%")
	require.True(t, ok)
	require.Equal(t, anim.PropX, tr.Prop)
	require.Equal(t, 1, tr.N)
	require.Equal(t, 2, tr.NKeys)
	require.Equal(t, anim.UnitPercent, tr.Unit)
	require.Equal(t, []float32{1, 3}, tr.Values)
	require.Nil(t, tr.Rel)
}
