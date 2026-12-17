// Tests for the kernel capabilities and the exported kernel API.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapabilityQueriesAreNilSafe(t *testing.T) {
	var n *Base
	var c *Metadata
	require.False(t, n.Has(CapTextInput))
	require.False(t, c.Has(CapTextInput))
	require.False(t, n.Has(CapPopupOwner))
	require.False(t, newTestCaption("").Has(CapPopupOwner))
}

func TestMetadataCarriesCapabilities(t *testing.T) {
	c := &Metadata{Name: "caps-funcs", Caps: CapPopupOwner | CapCanvas}
	require.True(t, c.Has(CapPopupOwner))
	require.True(t, c.Has(CapCanvas))
	require.False(t, c.Has(CapTextInput))
}

func TestKernelRectAndDamageAPI(t *testing.T) {
	ctx, root := rig()
	n := newTestCaption("").BaseWidget()
	n.X, n.Y, n.W, n.H = 10, 20, 30, 40
	root.Add(n)

	require.Equal(t, R(10, 20, 30, 40), NodeRect(n))
	require.True(t, n.Contains(10, 20))
	require.True(t, n.Contains(39, 59))
	require.False(t, n.Contains(40, 59))
	require.False(t, n.Contains(39, 60))

	ctx.FullDirty = false
	ctx.DirtyRect(R(1, 2, 3, 4))
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, R(1, 2, 3, 4), ctx.Dirty[0])
}

func TestMenuSpecCopyAndNewMenu(t *testing.T) {
	items := []MenuItem{{
		Text: "A",
		Fn:   func(any) {},
		Sub:  []MenuItem{{Text: "B"}},
	}}
	cp := MenuSpecCopy(items)
	require.Equal(t, items[0].Text, cp[0].Text)
	require.Len(t, cp[0].Sub, 1)
	cp[0].Sub[0].Text = "changed"
	require.Equal(t, "B", items[0].Sub[0].Text) // a deep copy
}

func rig() (*Context, *Base) {
	SetScale(1)
	MeasureReset()
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}

	return ctx, root
}
