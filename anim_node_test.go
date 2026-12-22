//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestAnimNodeHas(t *testing.T) {
	t.Run("AnimNodeClass", func(t *testing.T) {
		num := newTestScalar()

		num.Value = 3

		val, unit, ok := num.AnimationValue(anim.PropValue)
		require.True(t, ok)
		require.Equal(t, anim.UnitNone, unit)
		require.InDelta(t, 3, val[0], 1e-6)
		num.SetAnimationValue(anim.PropValue, []float32{7}, anim.UnitNone)

		require.InDelta(t, 7, num.Value, 1e-6)
		require.True(t, AnimNodeHas(num, anim.PropValue, 1))
		require.False(t, AnimNodeHas(num, anim.PropX, 1))

		n := newPropFixture()
		n.SetAnimationValue(anim.PropColor, []float32{0.1, 0.2, 0.3, 0.4}, anim.UnitColor)
		require.True(t, AnimNodeHas(n, anim.PropColor, 4))
		require.True(t, AnimNodeHas(n, anim.PropValue, 4))
		require.True(t, AnimNodeHas(n, anim.PropBackgroundColor, 4))
		require.False(t, AnimNodeHas(n, anim.PropX, 4))

		c, unit, ok := n.AnimationValue(anim.PropColor)

		require.True(t, ok)
		require.Equal(t, anim.UnitColor, unit)
		require.Equal(t, [4]float32{0.1, 0.2, 0.3, 0.4}, c)
		n.SetAnimationValue(anim.PropBackgroundColor, []float32{0.5, 0.6, 0.7, 0.8}, anim.UnitColor)
		require.True(t, n.HasBG)

		bg, unit, ok := n.AnimationValue(anim.PropBackgroundColor)

		require.True(t, ok)
		require.Equal(t, anim.UnitColor, unit)
		require.Equal(t, [4]float32{0.5, 0.6, 0.7, 0.8}, bg)
		require.Equal(t, c, n.Color)
	})

	t.Run("AnimNodeUnsupported", func(t *testing.T) {
		n := newTestStack()
		for _, prop := range []int{anim.PropColor, anim.PropValue, PropFactor} {
			require.False(t, AnimNodeHas(n, prop, 1))
			require.False(t, AnimNodeHas(n, prop, 4))
			n.SetAnimationValue(prop, []float32{1}, anim.UnitNone)
			n.SetAnimationValue(prop, []float32{1, 1, 1, 1}, anim.UnitColor)

			_, _, ok := n.AnimationValue(prop)
			require.False(t, ok)
		}

		_, _, ok := n.AnimationValue(anim.PropBackgroundColor)
		require.False(t, ok)
		require.False(t, AnimNodeHas(n, anim.PropBackgroundColor, 4))
		require.True(t, AnimNodeHas(newPropFixture(), anim.PropBackgroundColor, 4))
	})

	t.Run("AnimNodeLayoutTargets", func(t *testing.T) {
		n := newTestScalar()
		n.SetAnimationValue(PropFactor, []float32{0.25}, anim.UnitNone)
		n.SetAnimationValue(PropWeight, []float32{2}, anim.UnitNone)
		n.SetAnimationValue(anim.PropHeight, []float32{3}, anim.UnitNone)
		require.InDelta(t, 0.25, n.Factor, 0)
		require.InDelta(t, float32(2), n.Weight, 0)
		require.InDelta(t, float32(3), n.HeightUnits, 0)

		for prop, want := range map[int]float32{PropFactor: 0.25, PropWeight: 2, anim.PropHeight: 3} {
			require.True(t, AnimNodeHas(n, prop, 1))

			value, unit, ok := n.AnimationValue(prop)
			require.True(t, ok)
			require.Equal(t, anim.UnitNone, unit)
			require.InDelta(t, want, value[0], 0)
		}
	})
}

func TestBase_AnimationValue(t *testing.T) {
	n := newPropFixture()

	n.Value = 9
	n.SetAnimationValue(anim.PropValue, []float32{2}, anim.UnitNone)
	require.Equal(t, 2, n.Current)
	require.InDelta(t, 9.0, n.Value, 0)

	v, _, ok := n.AnimationValue(anim.PropValue)
	require.True(t, ok)
	require.InDelta(t, float32(2), v[0], 0)
}

func TestMountMotion(t *testing.T) {
	n := newTestStack()
	m := &Motion{
		Initial: map[int]any{anim.PropColor: "#ffffff"},
		Animate: map[int]any{PropFactor: []int{0, 1, 0}},
	}
	mountMotion(n.BaseWidget(), m)
	require.False(t, n.AnimationPlayer().Active())

	m.Animate[PropWeight] = 3
	mountMotion(n.BaseWidget(), m)
	require.True(t, n.AnimationPlayer().Active())
	n.AnimationPlayer().Tick(0)
	n.AnimationPlayer().Tick(350 * time.Millisecond)
	require.InDelta(t, float32(3), n.Weight, 0, "unsupported keyframes must not extend the default duration")
}

func TestBase_AnimationTarget(t *testing.T) {
	tracks := []anim.Track{{Prop: PropWeight, N: 1, NKeys: 2, Values: []float32{1, 3}}}

	t.Run("FreeCancelsCleanupPlayback", func(t *testing.T) {
		child := newTestStack()
		ctx := NewContext(newTestStack(child))

		defer ctx.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			anim.Tween(child, tracks, nil).Release()
		}
		anim.Tween(child, tracks, &v).Release()
		child.Free()
		require.False(t, child.AnimationPlayer().Active())
	})

	t.Run("CleanupKillsNextMotion", func(t *testing.T) {
		child := newTestStack()
		a := NewContext(newTestStack(child))

		defer a.Free()

		b := NewContext(newTestStack())

		defer b.Free()

		anim.Tween(child, tracks, nil).Release()

		middle := anim.Tween(child, tracks, nil)

		defer middle.Release()

		v := anim.DefaultMotionVars()

		v.Cleanup = middle.Kill
		anim.Tween(child, tracks, &v).Release()
		require.True(t, b.Root.Add(child))
		require.False(t, a.Playback.Active())
	})

	t.Run("CleanupStartsMotionDuringMove", func(t *testing.T) {
		child := newTestStack()
		a := NewContext(newTestStack(child))

		defer a.Free()

		b := NewContext(newTestStack())

		defer b.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			anim.Tween(child, tracks, nil).Release()
		}
		anim.Tween(child, tracks, &v).Release()
		require.True(t, b.Root.Add(child))
		require.False(t, a.Playback.Active())
		require.True(t, b.Playback.Active())
	})

	t.Run("CompletedHandleAfterFree", func(t *testing.T) {
		w := newTestStack()
		ctx := NewContext(w)
		ctx.Playback.SetClock(nil)

		m := anim.Tween(w, tracks, nil)

		defer m.Release()

		ctx.Playback.Tick(0)
		ctx.Playback.Tick(500 * time.Millisecond)
		require.False(t, ctx.Playback.Active())
		ctx.Free()

		other := NewContext(w)

		defer other.Free()

		w.Weight = 7

		m.Restart()
		require.InDelta(t, float32(7), w.Weight, 0)
	})

	t.Run("MountCompletedTimeline", func(t *testing.T) {
		w := newTestStack()
		player := w.AnimationPlayer()
		tl := player.Timeline(nil)

		defer tl.Release()

		m := anim.Tween(w, tracks, nil)
		tl.Add(m, "0")
		m.Release()
		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.False(t, player.Active())

		ctx := NewContext(w)

		defer ctx.Free()

		tl.Restart()
		require.True(t, ctx.Playback.Active())
		require.False(t, player.Active())
	})

	t.Run("ContextFreeStopsOwnedMotions", func(t *testing.T) {
		for _, header := range []bool{false, true} {
			child := newTestStack()
			root := newTestStack(child)
			ctx := NewContext(root)

			if header {
				child = newTestStack()
				ctx.SetHeader(newTestStack(child))
			}

			Opt{Animate: map[int]any{PropWeight: 3}}.Apply(child)
			require.True(t, ctx.Playback.Active())
			ctx.Free()
			require.False(t, ctx.Playback.Active())
		}
	})

	t.Run("FreeStopsConcreteWidgetMotion", func(t *testing.T) {
		w := newTestScalar()
		tracks := []anim.Track{{Prop: PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1}}}
		anim.Tween(w, tracks, nil).Release()
		require.True(t, w.AnimationPlayer().Active())
		w.Free()
		require.False(t, w.AnimationPlayer().Active())
	})
}

func TestBase_MoveHandlers(t *testing.T) {
	t.Run("MoveHandlersTransfersMotion", func(t *testing.T) {
		src, dst := newTestStack(), newTestStack()
		Opt{Animate: map[int]any{PropWeight: 3}}.Apply(src)
		dst.MoveHandlers(src)
		src.Free()
		dst.AnimationPlayer().Tick(0)
		dst.AnimationPlayer().Tick(350 * time.Millisecond)
		require.InDelta(t, float32(3), dst.Weight, 0)
	})

	t.Run("MoveHandlersClearsPreviousMotion", func(t *testing.T) {
		dst := newTestStack()
		Opt{Animate: map[int]any{PropWeight: 3}}.Apply(dst)
		require.True(t, dst.AnimationPlayer().Active())
		dst.MoveHandlers(newTestStack())
		require.False(t, dst.AnimationPlayer().Active())
	})
}

func TestMotionColor(t *testing.T) {
	color, ok := motionColor(Color3(1, 0, 0))
	require.True(t, ok)
	require.Equal(t, [4]float32{1, 0, 0, 1}, color)
}

func TestContext_Animating(t *testing.T) {
	t.Run("OtherFrameCannotDriveCallbacks", func(t *testing.T) {
		a := NewContext(newTestScalar())
		defer a.Free()

		b := NewContext(newTestStack())

		defer b.Free()

		r := gpu.NewRaster(100, 100)
		calls := 0
		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionUpdate
		v.On = func(*anim.Motion, int) { calls++ }

		m := anim.Tween(a.Root, []anim.Track{{Prop: PropWeight, N: 1, NKeys: 2, Values: []float32{0, 1}}}, &v)

		defer m.Release()

		_, drawErr := b.Render(r, 100, 100, true)
		require.NoError(t, drawErr)
		require.Zero(t, calls)

		_, drawErr = a.Render(r, 100, 100, true)
		require.NoError(t, drawErr)
		require.Positive(t, calls)
	})

	t.Run("IndependentPlayback", func(t *testing.T) {
		run := func() {
			ctx := NewContext(newTestScalar())
			defer ctx.Free()

			r := gpu.NewRaster(100, 100)

			for range 8 {
				m := anim.Tween(
					ctx.Root,
					[]anim.Track{{Prop: PropWeight, N: 1, NKeys: 2, Values: []float32{0, 1}}},
					nil,
				)
				_, drawErr := ctx.Render(r, 100, 100, true)
				require.NoError(t, drawErr)
				m.Kill()
				m.Release()
			}
		}
		done := make(chan struct{})

		go func() {
			defer close(done)

			run()
		}()

		run()
		<-done
	})

	t.Run("OnlyVisibleOwnerNeedsFrames", func(t *testing.T) {
		panel := newPropFixture()

		panel.Meta.Flags |= ClsCollapsible

		child := newTestScalar()
		panel.Add(child)

		ctx := NewContext(panel)

		defer ctx.Free()

		other := NewContext(newTestStack())

		defer other.Free()

		m := anim.Tween(child, []anim.Track{{Prop: PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1}}}, nil)

		defer m.Release()

		require.True(t, ctx.Animating())
		require.False(t, other.Animating())
		panel.SetCollapsed(true)
		require.False(t, ctx.Animating())
		m.Pause()
		panel.SetCollapsed(false)
		require.False(t, ctx.Animating())
		m.Resume()
		require.True(t, ctx.Animating())
	})

	n := newTestScalar()
	ctx := NewContext(n)

	defer ctx.Free()

	ctx.Playback.SetLagSmoothing(0, 0)
	ctx.Playback.SetClock(nil)

	mv := anim.DefaultMotionVars()

	mv.Duration = time.Second
	mv.Ease, _ = anim.ParseEase("linear")
	anim.Tween(n, []anim.Track{{Prop: anim.PropValue, N: 1, NKeys: 2, Values: []float32{0, 10}}}, &mv).Release()
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")

	ctx.Playback.Tick(0)
	ctx.Playback.Tick(time.Second)
	ctx.Playback.Tick(1010 * time.Millisecond)
	require.InDelta(t, 10.0, n.Value, 0)
	require.False(t, ctx.Animating())
}

func TestContext_SetAnimations(t *testing.T) {
	a, b := NewContext(nil), NewContext(nil)
	defer a.Free()
	defer b.Free()

	a.SetAnimations(false)
	require.True(t, a.Playback.ReducedMotion())
	require.False(t, a.AnimationsEnabled())
	require.True(t, b.AnimationsEnabled())
}

func TestMotionEase(t *testing.T) {
	e, ok := motionEase([]float64{0.25, 0.1, 0.35, 1})
	require.True(t, ok)
	require.Equal(t, anim.EaseBezier(0.25, 0.1, 0.35, 1), e)

	_, ok = motionEase("power1.out")
	require.True(t, ok)
}

func TestScalarTrack(t *testing.T) {
	tr, ok := motionTrack(anim.PropX, 1, "3%")
	require.True(t, ok)
	require.Equal(t, anim.PropX, tr.Prop)
	require.Equal(t, 1, tr.N)
	require.Equal(t, 2, tr.NKeys)
	require.Equal(t, anim.UnitPercent, tr.Unit)
	require.Equal(t, []float32{1, 3}, tr.Values)
	require.Nil(t, tr.Rel)
}
