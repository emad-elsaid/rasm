//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestMotionPropsMount(t *testing.T) {
	if !kit.AnimAvailable() {
		t.Skip("the noanim build has no engine")
	}
	n := widgets.NumberSlider("V", 0.8, widgets.NumberOpts{Opts: Opts{
		Initial:    map[string]any{"value": 0.0},
		Animate:    map[string]any{"value": 1.0},
		Transition: map[string]any{"duration": 1.0},
	}})
	require.NotNil(t, MotionOf(n), "the metadata is kept")
	kit.AnimTick(0)
	kit.AnimTick(0.25)
	mid := n.Value
	require.Greater(t, mid, 0.1)
	require.Less(t, mid, 0.9)
	for tick := 0.3; tick <= 3.0; tick += 0.1 { // lag smoothing clamps a big jump
		kit.AnimTick(tick)
	}
	require.InDelta(t, 1.0, n.Value, 1e-3)
}

func TestMotionHeldInitial(t *testing.T) {
	if !kit.AnimAvailable() {
		t.Skip("the noanim build has no engine")
	}
	n := widgets.NumberSlider("V", 0.8, widgets.NumberOpts{Opts: Opts{
		Initial: map[string]any{"value": 0.0},
		Animate: map[string]any{"factor": 0.0},
	}})
	require.InDelta(t, 0.8, n.Value, 1e-6, "the constructor wins until the first tick")
	kit.AnimTick(0)
	kit.AnimTick(0.01)
	require.InDelta(t, 0.0, n.Value, 1e-6, "an initial-only value holds from the first tick")
}
