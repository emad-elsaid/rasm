//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func TestMotionPropsMount(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	n := number.NewNumberSlider("V", 0.8, number.NumberOpts{
		Initial:    map[int]any{anim.PropValue: 0.0},
		Animate:    map[int]any{anim.PropValue: 1.0},
		Transition: map[string]any{"duration": 1.0},
	})
	require.NotNil(t, kit.MotionOf(n), "the metadata is kept")
	anim.Tick(0)
	anim.Tick(0.25)
	mid := n.Value
	require.Greater(t, mid, 0.1)
	require.Less(t, mid, 0.9)

	for tick := 0.3; tick <= 3.0; tick += 0.1 { // lag smoothing clamps a big jump
		anim.Tick(tick)
	}
	require.InDelta(t, 1.0, n.Value, 1e-3)
}

func TestMotionHeldInitial(t *testing.T) {
	if !anim.Available() {
		t.Skip("the noanim build has no engine")
	}
	n := number.NewNumberSlider("V", 0.8, number.NumberOpts{
		Initial: map[int]any{anim.PropValue: 0.0},
		Animate: map[int]any{kit.PropWeight: 0.0},
	})
	require.InDelta(t, 0.8, n.Value, 1e-6, "the constructor wins until the first tick")
	anim.Tick(0)
	anim.Tick(0.01)
	require.InDelta(t, 0.0, n.Value, 1e-6, "an initial-only value holds from the first tick")
}
