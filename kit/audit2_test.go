//go:build !noanim

// Regression tests for the whole-port audit (kit core findings).
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContextAnimatingIncludesMotions(t *testing.T) {
	resetAnimEngine()
	AnimSetHostClock(false)
	defer AnimSetHostClock(false)
	ctx := NewContext(NewNode("column"))
	o := &testTarget{}
	v := linearVars(1)
	Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")
	AnimTick(0)
	AnimTick(1)
	AnimTick(1.01)
	require.False(t, ctx.Animating())
}

func TestFreeRecursesIntoRefLessChildren(t *testing.T) {
	freed := 0
	cls := NewClassFromFuncs(&Funcs{Name: "free-child", Free: func(n *Node) { freed++ }})
	RegisterClass(cls)
	parent := NewNode("column")
	child := NewNode("free-child")
	parent.Add(child)
	parent.Free()
	require.Equal(t, 1, freed)

	// host-owned children are detached, not freed
	freed = 0
	parent2 := NewNode("column")
	child2 := NewNode("free-child")
	child2.Ref = "host"
	parent2.Add(child2)
	parent2.Free()
	require.Zero(t, freed)
	require.Nil(t, child2.Parent)
}

func TestHitAtAndLinkFields(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100
	b := NewNode("button")
	b.Text = "B"
	b.X, b.Y, b.W, b.H = 10, 10, 50, 20
	root.Add(b)
	require.Equal(t, b, ctx.HitAt(20, 15))

	a, c := NewNode("number"), NewNode("number")
	row := NewNode("column")
	row.Add(a)
	row.Add(c)
	LinkFields([]*Node{a, c})
	require.NotZero(t, row.Flags&NFVector)
	require.Equal(t, []*Node{c}, a.Linked)
	require.Equal(t, []*Node{a}, c.Linked)
}

func TestNormalColorKeepsSigns(t *testing.T) {
	n := NewNode("normal")
	require.NotNil(t, n)
	SetPropColor(n, "color", [4]float32{-0.5, 1.5, 0.25, 1})
	require.InDelta(t, -0.5, n.Color[0], 1e-6)
	require.InDelta(t, 1.5, n.Color[1], 1e-6)
}
