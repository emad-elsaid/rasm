//go:build !noanim

// Motion props mount on the kit engine (bui.motion.mount).
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestMotionPropsMount(t *testing.T) {
	if !kit.AnimAvailable() {
		t.Skip("the noanim build has no engine")
	}
	n := NumberSlider("V", 0.8, NumberOpts{Opts: Opts{
		Initial:    map[string]any{"value": 0.0},
		Animate:    map[string]any{"value": 1.0},
		Transition: map[string]any{"duration": 1.0},
	}})
	require.NotNil(t, MotionOf(n), "the metadata is kept")
	kit.AnimTick(0)
	kit.AnimTick(0.25)
	mid := kit.GetNum(n, "value")
	require.Greater(t, mid, 0.1)
	require.Less(t, mid, 0.9)
	for tick := 0.3; tick <= 3.0; tick += 0.1 { // lag smoothing clamps a big jump
		kit.AnimTick(tick)
	}
	require.InDelta(t, 1.0, kit.GetNum(n, "value"), 1e-3)
}

func TestMotionHeldInitial(t *testing.T) {
	if !kit.AnimAvailable() {
		t.Skip("the noanim build has no engine")
	}
	n := NumberSlider("V", 0.8, NumberOpts{Opts: Opts{
		Initial: map[string]any{"value": 0.0},
		Animate: map[string]any{"factor": 0.0},
	}})
	require.InDelta(t, 0.8, kit.GetNum(n, "value"), 1e-6, "the constructor wins until the first tick")
	kit.AnimTick(0)
	kit.AnimTick(0.01)
	require.InDelta(t, 0.0, kit.GetNum(n, "value"), 1e-6, "an initial-only value holds from the first tick")
}

func TestMotionColorTrack(t *testing.T) {
	if !kit.AnimAvailable() {
		t.Skip("the noanim build has no engine")
	}
	n := ColorSwatch("", Color{0, 0, 0, 1}, SwatchOpts{})
	require.NotNil(t, n)
	m := &Motion{
		Initial: map[string]any{"color": "#000000"},
		Animate: map[string]any{"color": "#ffffff"},
	}
	tr, ok := motionTrack("color", m.Initial["color"], m.Animate["color"])
	require.True(t, ok)
	require.Equal(t, 4, tr.N)
	require.Equal(t, kit.UnitColor, tr.Unit)
	require.Equal(t, 2, tr.NKeys)
}

func motionTracks(nkeys int) []kit.Track {
	vals := make([]float32, nkeys)
	return []kit.Track{{Prop: kit.PropX, N: 1, NKeys: nkeys, Values: vals}}
}

func TestMotionSpringForms(t *testing.T) {
	vars := kit.MotionVarsDefault()
	applyTransition(&vars, map[string]any{"type": "spring", "bounce": 0.5, "visual_duration": 0.6}, motionTracks(1), 1)
	require.Equal(t, kit.MotionSpringKind, vars.Kind)
	require.Equal(t, kit.SpringBounce(0.5, 0.6), vars.Spring, "bounce + visual_duration")

	vars = kit.MotionVarsDefault()
	applyTransition(&vars, map[string]any{"type": "spring", "duration": 0.4, "bounce": 0.5, "velocity": 1.0, "mass": 2.0}, motionTracks(1), 1)
	require.Equal(t, kit.SpringDuration(0.4, 0.5, 1.0, 2.0), vars.Spring, "duration + bounce")

	vars = kit.MotionVarsDefault()
	applyTransition(&vars, map[string]any{"type": "spring", "stiffness": 300, "damping": 20, "bounce": 0.9}, motionTracks(1), 1)
	require.InDelta(t, 300, vars.Spring.Stiffness, 1e-6, "explicit stiffness wins")
	require.InDelta(t, 20, vars.Spring.Damping, 1e-6)
}

func TestMotionKeyframeDefaults(t *testing.T) {
	vars := kit.MotionVarsDefault()
	applyTransition(&vars, nil, motionTracks(3), 3)
	require.InDelta(t, 0.8, vars.Duration, 1e-6, "Motion's keyframe duration")
	applyTransition(&vars, map[string]any{"duration": 0.2}, motionTracks(3), 3)
	require.InDelta(t, 0.2, vars.Duration, 1e-6)
}

func TestMotionBounceWithoutSpringTypeIsTween(t *testing.T) {
	vars := kit.MotionVarsDefault()
	applyTransition(&vars, map[string]any{"bounce": 0.5, "visual_duration": 0.6}, motionTracks(1), 1)
	require.Equal(t, kit.MotionTweenKind, vars.Kind, "ui props are not physical")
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
	require.Equal(t, kit.EaseBezier(0.25, 0.1, 0.35, 1), e)
	_, ok = motionEase("power1.out")
	require.True(t, ok)
}

func TestMotionFloat32Keyframes(t *testing.T) {
	tr, ok := motionTrack("value", nil, []float32{0, 1, 0.5})
	require.True(t, ok, "[]float32 is keyframes")
	require.Equal(t, 3, tr.NKeys)
	require.Equal(t, 1, tr.N)
}
