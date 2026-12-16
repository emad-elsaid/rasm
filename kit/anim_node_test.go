//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func TestAnimNodeClass(t *testing.T) {
	num := NewLabel().BaseWidget()
	num.Value = 3
	val, unit, ok := num.AnimationValue(anim.PropValue)
	require.True(t, ok)
	require.Equal(t, anim.UnitNone, unit)
	require.InDelta(t, 3, val[0], 1e-6)
	num.SetAnimationValue(anim.PropValue, []float32{7}, anim.UnitNone)
	require.InDelta(t, 7, num.Value, 1e-6)
	require.True(t, AnimNodeHas(num, anim.PropValue, 1))
	require.False(t, AnimNodeHas(num, anim.PropX, 1))

	n := NewColumn().BaseWidget()
	n.Color = [4]float32{0.1, 0.2, 0.3, 0.4}
	require.True(t, AnimNodeHas(n, anim.PropColor, 4))
	require.True(t, AnimNodeHas(n, anim.PropBackgroundColor, 4))
	require.False(t, AnimNodeHas(n, anim.PropX, 4))
	c, unit, ok := n.AnimationValue(anim.PropBackgroundColor)
	require.True(t, ok)
	require.Equal(t, anim.UnitColor, unit)
	require.Equal(t, n.Color, c)
	n.SetAnimationValue(anim.PropBackgroundColor, []float32{0.5, 0.6, 0.7, 0.8}, anim.UnitColor)
	gb, ok := GetPropColor(n, "bg")
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0.6, 0.7, 0.8}, gb)
}

func TestContextAnimatingIncludesMotions(t *testing.T) {
	anim.Exit()
	anim.SetLagSmoothing(0, 0)
	anim.SetHostClock(false)
	defer anim.SetHostClock(false)
	ctx := NewContext(NewColumn())
	n := NewLabel().BaseWidget()
	mv := anim.DefaultMotionVars()
	mv.Duration = 1
	mv.Ease, _ = anim.ParseEase("linear")
	anim.Tween(n, []anim.Track{{Prop: anim.PropValue, N: 1, NKeys: 2, Values: []float32{0, 10}}}, &mv).Release()
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")
	anim.Tick(0)
	anim.Tick(1)
	anim.Tick(1.01)
	require.False(t, ctx.Animating())
}

func TestAnimationsOffEnablesReducedMotion(t *testing.T) {
	defer SetAnimations(true)
	anim.SetReducedMotion(false)
	SetAnimations(false)
	require.True(t, anim.ReducedMotion())
	require.False(t, ImageTick())
}
