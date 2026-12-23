// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/stretchr/testify/require"
)

func TestMotionTrack(t *testing.T) {
	tr, _, ok := motionTrack(anim.PropColor, nil, Color3(1, 0, 0))
	require.True(t, ok)
	require.Equal(t, []float32{1, 0, 0, 1}, tr.Values)
}

func tickedValue(t *testing.T, start float64, m *Motion, at time.Duration) float64 {
	t.Helper()

	n := newTestScalar()

	n.Value = start
	mountMotion(n.BaseWidget(), m)
	n.AnimationPlayer().Tick(0)
	n.AnimationPlayer().Tick(at)

	return n.Value
}
