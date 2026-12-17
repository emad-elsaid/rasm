// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type acceptingClass struct {
	Base
	accept func(child *Base) bool
}

func (c *acceptingClass) Accept(child *Base) bool {
	return c.accept(child)
}

func TestDetachClearsVacatedSlot(t *testing.T) {
	root := newTestStack().BaseWidget()
	a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	root.Add(a)
	root.Add(b)
	root.Add(c)
	backing := root.Kids[:3:3]
	root.Remove(a)
	require.Equal(t, []*Base{b, c}, root.Kids)
	require.Nil(t, backing[2], "the vacated slot must not retain the node")
}

func TestAddAtAcrossParentsAcceptsOnce(t *testing.T) {
	calls := 0
	stateful := &acceptingClass{
		Meta: Metadata{Name: "stateful"},
		accept: func(child *Base) bool {
			calls++

			return calls == 1
		},
	}
	from, to := newTestStack().BaseWidget(), InitBase(stateful)
	child := newTestStack().BaseWidget()
	from.Add(child)
	require.True(t, to.Add(child))
	require.Equal(t, 1, calls)
	require.Equal(t, to, child.Parent)
	require.Equal(t, []*Base{child}, to.Kids)
	require.Zero(t, from.ChildCount())
}

func TestContextForgetAndFreeClearAnim(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	root.Add(a)
	root.Add(b)
	root.Add(c)
	ctx.Anim = []*Base{a, b, c}
	ctx.AnimStart = []float64{1, 2, 3}
	ctx.AnimFrom = []float32{1, 2, 3}
	backing := ctx.Anim[:3:3]
	ctx.forget(a)
	require.Equal(t, []*Base{c, b}, ctx.Anim)
	require.Nil(t, backing[2], "vacated Anim slot must be cleared")

	ctx.Anim = []*Base{b, c}
	ctx.AnimStart = []float64{1, 2}
	ctx.AnimFrom = []float32{1, 2}
	ctx.Free()
	require.Nil(t, ctx.Anim)
	require.Nil(t, ctx.AnimStart)
	require.Nil(t, ctx.AnimFrom)
}
