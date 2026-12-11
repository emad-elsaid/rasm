//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/stretchr/testify/require"
)

func TestAnimNodeClass(t *testing.T) {
	num := NewNode("number")
	num.Value = 3
	var val [4]float32
	unit := 0
	require.Equal(t, 1, AnimNode.Get(num, anim.PropValue, &val, &unit))
	require.Equal(t, anim.UnitNone, unit)
	require.InDelta(t, 3, val[0], 1e-6)
	AnimNode.Set(num, anim.PropValue, []float32{7}, 1, anim.UnitNone)
	require.InDelta(t, 7, num.Value, 1e-6)
	require.True(t, AnimNodeHas(num, anim.PropValue, 1))
	require.False(t, AnimNodeHas(num, anim.PropX, 1))

	n := NewNode("column")
	n.Color = [4]float32{0.1, 0.2, 0.3, 0.4}
	require.True(t, AnimNodeHas(n, anim.PropColor, 4))
	require.True(t, AnimNodeHas(n, anim.PropBackgroundColor, 4))
	require.False(t, AnimNodeHas(n, anim.PropX, 4))
	var c [4]float32
	unit = 0
	require.Equal(t, 4, AnimNode.Get(n, anim.PropBackgroundColor, &c, &unit))
	require.Equal(t, anim.UnitColor, unit)
	require.Equal(t, n.Color, c)
	AnimNode.Set(n, anim.PropBackgroundColor, []float32{0.5, 0.6, 0.7, 0.8}, 4, anim.UnitColor)
	gb, ok := GetPropColor(n, "bg")
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0.6, 0.7, 0.8}, gb)
}

func TestContextAnimatingIncludesMotions(t *testing.T) {
	anim.AnimExit()
	anim.AnimSetLagSmoothing(0, 0)
	anim.AnimSetHostClock(false)
	defer anim.AnimSetHostClock(false)
	ctx := NewContext(NewNode("column"))
	var v [4]float32
	cls := &anim.AnimClass{
		Get: func(any, int, *[4]float32, *int) int { return 1 },
		Set: func(_ any, _ int, value []float32, _, _ int) { v[0] = value[0] },
	}
	mv := anim.MotionVarsDefault()
	mv.Duration = 1
	anim.EaseParse("linear", &mv.Ease)
	anim.Tween(cls, &v, []anim.Track{{Prop: anim.PropX, N: 1, NKeys: 2, Values: []float32{0, 10}}}, &mv)
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")
	anim.AnimTick(0)
	anim.AnimTick(1)
	anim.AnimTick(1.01)
	require.False(t, ctx.Animating())
}

func TestAnimationsOffEnablesReducedMotion(t *testing.T) {
	defer SetAnimations(true)
	anim.AnimSetReducedMotion(false)
	SetAnimations(false)
	require.True(t, anim.AnimReducedMotion())
	require.False(t, ImageTick())
}

func pickerRig(t *testing.T) (*Context, *Node) {
	t.Helper()
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200
	return ctx, root
}

func TestPopoverBodySurvivesClose(t *testing.T) {
	ctx, root := pickerRig(t)
	pop := NewNode("popover")
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := NewNode("column")
	keep := labelNode("survives")
	body.Add(keep)
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Class.Press(pop, &InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())

	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
	require.Same(t, pop, body.Parent)
	require.Contains(t, body.Kids, keep)
}
