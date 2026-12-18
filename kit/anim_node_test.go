//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/anim"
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
		require.Equal(t, 0.25, n.Factor)
		require.Equal(t, float32(2), n.Weight)
		require.Equal(t, float32(3), n.HeightUnits)

		for prop, want := range map[int]float32{PropFactor: 0.25, PropWeight: 2, anim.PropHeight: 3} {
			require.True(t, AnimNodeHas(n, prop, 1))
			value, unit, ok := n.AnimationValue(prop)
			require.True(t, ok)
			require.Equal(t, anim.UnitNone, unit)
			require.Equal(t, want, value[0])
		}
	})
}

func TestBase_AnimationValue(t *testing.T) {
	n := newPropFixture()
	n.Value = 9
	n.SetAnimationValue(anim.PropValue, []float32{2}, anim.UnitNone)
	require.Equal(t, 2, n.Current)
	require.Equal(t, 9.0, n.Value)
	v, _, ok := n.AnimationValue(anim.PropValue)
	require.True(t, ok)
	require.Equal(t, float32(2), v[0])
}

func TestMountMotion(t *testing.T) {
	anim.Exit()
	t.Cleanup(anim.Exit)
	n := newTestStack()
	m := &Motion{
		Initial: map[int]any{anim.PropColor: "#ffffff"},
		Animate: map[int]any{PropFactor: []int{0, 1, 0}},
	}
	mountMotion(n.BaseWidget(), m)
	require.False(t, anim.Active())

	m.Animate[PropWeight] = 3
	mountMotion(n.BaseWidget(), m)
	require.True(t, anim.Active())
	anim.Tick(0)
	anim.Tick(350 * time.Millisecond)
	require.Equal(t, float32(3), n.Weight, "unsupported keyframes must not extend the default duration")
}

func TestBase_AnimationTarget(t *testing.T) {
	t.Run("ContextFreeStopsOwnedMotions", func(t *testing.T) {
		anim.Exit()
		t.Cleanup(anim.Exit)

		for _, header := range []bool{false, true} {
			child := newTestStack()
			root := newTestStack(child)
			ctx := NewContext(root)
			if header {
				child = newTestStack()
				ctx.SetHeader(newTestStack(child))
			}
			Opt{Animate: map[int]any{PropWeight: 3}}.Apply(child)
			require.True(t, anim.Active())
			ctx.Free()
			require.False(t, anim.Active())
		}
	})

	t.Run("FreeStopsConcreteWidgetMotion", func(t *testing.T) {
		anim.Exit()
		t.Cleanup(anim.Exit)
		w := newTestScalar()
		tracks := []anim.Track{{Prop: PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1}}}
		anim.Tween(w, tracks, nil).Release()
		require.True(t, anim.Active())
		w.Free()
		require.False(t, anim.Active())
	})
}

func TestBase_MoveHandlers(t *testing.T) {
	t.Run("MoveHandlersTransfersMotion", func(t *testing.T) {
		anim.Exit()
		t.Cleanup(anim.Exit)
		src, dst := newTestStack(), newTestStack()
		Opt{Animate: map[int]any{PropWeight: 3}}.Apply(src)
		dst.MoveHandlers(src)
		src.Free()
		anim.Tick(0)
		anim.Tick(350 * time.Millisecond)
		require.Equal(t, float32(3), dst.Weight)
	})

	t.Run("MoveHandlersClearsPreviousMotion", func(t *testing.T) {
		anim.Exit()
		t.Cleanup(anim.Exit)
		dst := newTestStack()
		Opt{Animate: map[int]any{PropWeight: 3}}.Apply(dst)
		require.True(t, anim.Active())
		dst.MoveHandlers(newTestStack())
		require.False(t, anim.Active())
	})
}

func TestMotionColor(t *testing.T) {
	color, ok := motionColor(Color3(1, 0, 0))
	require.True(t, ok)
	require.Equal(t, [4]float32{1, 0, 0, 1}, color)
}

func TestContext_Animating(t *testing.T) {
	t.Run("OnlyVisibleOwnerNeedsFrames", func(t *testing.T) {
		anim.Exit()
		t.Cleanup(anim.Exit)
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

	anim.Exit()
	anim.SetLagSmoothing(0, 0)
	anim.SetHostClock(false)
	defer anim.SetHostClock(false)
	ctx := NewContext(newTestStack())
	n := newTestScalar()
	mv := anim.DefaultMotionVars()
	mv.Duration = time.Second
	mv.Ease, _ = anim.ParseEase("linear")
	anim.Tween(n, []anim.Track{{Prop: anim.PropValue, N: 1, NKeys: 2, Values: []float32{0, 10}}}, &mv).Release()
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")
	anim.Tick(0)
	anim.Tick(time.Second)
	anim.Tick(1010 * time.Millisecond)
	require.Equal(t, 10.0, n.Value)
	require.False(t, ctx.Animating())
}

func TestSetAnimations(t *testing.T) {
	defer SetAnimations(true)
	anim.SetReducedMotion(false)
	SetAnimations(false)
	require.True(t, anim.ReducedMotion())
	require.False(t, ImageTick())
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
