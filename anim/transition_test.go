// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestApplyTransition(t *testing.T) {
	t.Run("MotionSpringForms", func(t *testing.T) {
		vars := DefaultMotionVars()
		ApplyTransition(
			&vars, nil,
			map[string]any{"type": "spring", "bounce": 0.5, "visual_duration": 600 * time.Millisecond},
			1,
		)
		require.Equal(t, MotionSpringKind, vars.Kind)
		require.Equal(t, SpringBounce(0.5, 600*time.Millisecond), vars.Spring, "bounce + visual_duration")

		vars = DefaultMotionVars()
		ApplyTransition(
			&vars, nil,
			map[string]any{
				"type":     "spring",
				"duration": 400 * time.Millisecond,
				"bounce":   0.5,
				"velocity": 1.0,
				"mass":     2.0,
			},
			1,
		)
		require.Equal(t, SpringDuration(400*time.Millisecond, 0.5, 1.0, 2.0), vars.Spring, "duration + bounce")

		vars = DefaultMotionVars()
		ApplyTransition(&vars, nil, map[string]any{"type": "spring", "stiffness": 300, "damping": 20, "bounce": 0.9}, 1)
		require.InDelta(t, 300, vars.Spring.Stiffness, 1e-6, "explicit stiffness wins")
		require.InDelta(t, 20, vars.Spring.Damping, 1e-6)
	})

	t.Run("MotionBounceWithoutSpringTypeIsTween", func(t *testing.T) {
		vars := DefaultMotionVars()
		ApplyTransition(&vars, nil, map[string]any{"bounce": 0.5, "visual_duration": 600 * time.Millisecond}, 1)
		require.Equal(t, MotionTweenKind, vars.Kind, "ui props are not physical")
	})
}

func TestMotionEase(t *testing.T) {
	e, ok := motionEase([]float64{0.25, 0.1, 0.35, 1})
	require.True(t, ok)
	require.Equal(t, EaseBezier(0.25, 0.1, 0.35, 1), e)

	_, ok = motionEase("power1.out")
	require.True(t, ok)
}
