// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/stretchr/testify/require"
)

func TestContext_SetAnimationClock(t *testing.T) {
	t.Run("ConcurrentTransitions", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		now := time.Second

		ctx.SetAnimationClock(func() time.Duration { return now })

		last := newPropFixture()

		last.Meta.AnimTime = time.Second
		last.Anim = 0

		for range 64 {
			ctx.AnimBegin(newPropFixture())
		}

		ctx.AnimBegin(last)

		now += time.Second

		ctx.animStep()
		require.InDelta(t, float32(1), last.Anim, 0)
	})

	t.Run("ContextAnimationClocksAreIndependent", func(t *testing.T) {
		ctx1 := NewContext(newTestStack())
		ctx2 := NewContext(newTestStack())
		now1, now2 := 10*time.Second, 20*time.Second

		ctx1.SetAnimationClock(func() time.Duration { return now1 })
		ctx2.SetAnimationClock(func() time.Duration { return now2 })

		n1 := newPropFixture()
		n2 := newPropFixture()

		n1.Meta.AnimTime = time.Second
		n2.Meta.AnimTime = time.Second

		ctx1.AnimBegin(n1)
		ctx2.AnimBegin(n2)

		if !anim.Available() {
			require.InDelta(t, float32(1), n1.Anim, 0)
			require.InDelta(t, float32(1), n2.Anim, 0)
			require.False(t, ctx1.Animating())
			require.False(t, ctx2.Animating())

			return
		}

		now1 = 10500 * time.Millisecond
		now2 = 20250 * time.Millisecond

		ctx1.animStep()
		ctx2.animStep()

		require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
		require.InDelta(t, 0.25, float64(n2.Anim), 0.02)

		now1 = 10500 * time.Millisecond

		now1New := 100 * time.Second

		ctx1.SetAnimationClock(func() time.Duration { return now1New })
		ctx1.animStep()
		require.InDelta(t, 0.5, float64(n1.Anim), 0.02)
		require.Len(t, ctx2.Anim, 1)

		now1New = 100250 * time.Millisecond

		ctx1.animStep()
		require.InDelta(t, 0.75, float64(n1.Anim), 0.02)

		now1New = 100500 * time.Millisecond

		ctx1.animStep()
		require.InDelta(t, float32(1), n1.Anim, 0)
		require.Empty(t, ctx1.Anim)
		require.Len(t, ctx2.Anim, 1)
	})

	t.Run("ContextAnimationClockCanReset", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		ctx.SetAnimationClock(func() time.Duration { return time.Second })
		ctx.SetAnimationClock(nil)

		before := Now()
		now := ctx.Now()
		after := Now()

		require.GreaterOrEqual(t, now, before)
		require.LessOrEqual(t, now, after)
	})
}

func TestContext_Now(t *testing.T) {
	ctx := &Context{}
	before := Now()
	now := ctx.Now()
	after := Now()

	require.GreaterOrEqual(t, now, before)
	require.LessOrEqual(t, now, after)
}

func TestEvalNumber(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.28318, v, 1e-4)

	_, ok = EvalNumber("nope(")
	require.False(t, ok)
}
