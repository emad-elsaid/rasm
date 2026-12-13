// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetachClearsVacatedSlot(t *testing.T) {
	root := NewColumn()
	a, b, c := NewColumn(), NewColumn(), NewColumn()
	root.Add(a)
	root.Add(b)
	root.Add(c)
	backing := root.Kids[:3:3]
	root.Remove(a)
	require.Equal(t, []*Node{b, c}, root.Kids)
	require.Nil(t, backing[2], "the vacated slot must not retain the node")
}

func TestAddAtAcrossParentsAcceptsOnce(t *testing.T) {
	calls := 0
	stateful := &Class{
		Name: "stateful",
		Accept: func(n, child *Node) bool {
			calls++
			return calls == 1
		},
	}
	from, to := NewColumn(), NewNode(stateful)
	child := NewColumn()
	from.Add(child)
	require.True(t, to.Add(child))
	require.Equal(t, 1, calls)
	require.Equal(t, to, child.Parent)
	require.Equal(t, []*Node{child}, to.Kids)
	require.Zero(t, from.ChildCount())
}

func TestContextForgetAndFreeClearAnim(t *testing.T) {
	root := NewColumn()
	ctx := NewContext(root)
	a, b, c := NewColumn(), NewColumn(), NewColumn()
	root.Add(a)
	root.Add(b)
	root.Add(c)
	ctx.Anim = []*Node{a, b, c}
	ctx.AnimStart = []float64{1, 2, 3}
	ctx.AnimFrom = []float32{1, 2, 3}
	backing := ctx.Anim[:3:3]
	ctx.forget(a)
	require.Equal(t, []*Node{c, b}, ctx.Anim)
	require.Nil(t, backing[2], "vacated Anim slot must be cleared")

	ctx.Multi = []*Node{b, c}
	multi := ctx.Multi[:2:2]
	ctx.forget(b)
	require.Nil(t, multi[0])
	require.Nil(t, multi[1])

	ctx.Anim = []*Node{b, c}
	ctx.AnimStart = []float64{1, 2}
	ctx.AnimFrom = []float32{1, 2}
	ctx.Free()
	require.Nil(t, ctx.Anim)
	require.Nil(t, ctx.AnimStart)
	require.Nil(t, ctx.AnimFrom)
}
