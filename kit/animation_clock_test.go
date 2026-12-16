// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContextAnimationClocksAreIndependent(t *testing.T) {
	ctx1 := NewContext(NewColumn())
	ctx2 := NewContext(NewColumn())
	now1, now2 := 10.0, 20.0
	ctx1.SetAnimationClock(func() float64 { return now1 })
	ctx2.SetAnimationClock(func() float64 { return now2 })

	n1 := NewColumn().BaseWidget()
	n2 := NewColumn().BaseWidget()
	n1.Meta.AnimTime = 1
	n2.Meta.AnimTime = 1
	ctx1.AnimBegin(n1)
	ctx2.AnimBegin(n2)

	now1 = 10.5
	now2 = 20.25
	ctx1.animStep()
	ctx2.animStep()

	require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
	require.InDelta(t, 0.25, float64(n2.Anim), 0.02)

	now1 = 10.5
	now1New := 100.0
	ctx1.SetAnimationClock(func() float64 { return now1New })
	ctx1.animStep()
	require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
	require.Len(t, ctx2.Anim, 1)

	now1New = 100.25
	ctx1.animStep()
	require.InDelta(t, 0.75, float64(n1.Anim), 0.02)

	now1New = 100.5
	ctx1.animStep()
	require.Equal(t, float32(1), n1.Anim)
	require.Len(t, ctx1.Anim, 0)
	require.Len(t, ctx2.Anim, 1)
}

func TestContextAnimationClockCanReset(t *testing.T) {
	ctx := NewContext(NewColumn())
	ctx.SetAnimationClock(func() float64 { return 1 })
	ctx.SetAnimationClock(nil)

	before := NowSeconds()
	now := ctx.animationNow()
	after := NowSeconds()
	require.GreaterOrEqual(t, now, before)
	require.LessOrEqual(t, now, after)
}

func TestContextAnimationClockDefaultsToGlobalClock(t *testing.T) {
	ctx := &Context{}
	before := NowSeconds()
	now := ctx.animationNow()
	after := NowSeconds()
	require.GreaterOrEqual(t, now, before)
	require.LessOrEqual(t, now, after)
}
