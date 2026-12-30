// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the kernel capabilities and the exported kernel API.

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNextEditable(t *testing.T) {
	root := newTestStack()
	for range 513 {
		n := newTestStack().BaseWidget()

		n.Meta.Flags = FlagTabStop
		root.Add(n)
	}

	require.Same(t, root.ChildBase(512), nextEditable(root.ChildBase(511), 1))
	require.Same(t, root.ChildBase(512), nextEditable(root.ChildBase(0), -1))
}

func TestMetadata_Has(t *testing.T) {
	t.Run("CapabilityQueriesAreNilSafe", func(t *testing.T) {
		var (
			n *Base
			c *Metadata
		)

		require.False(t, n.Has(FlagTextInput))
		require.False(t, c.Has(FlagTextInput))
		require.False(t, n.Has(FlagPopupOwner))
		require.False(t, newTestCaption("").Has(FlagPopupOwner))
	})

	t.Run("MetadataCarriesCapabilities", func(t *testing.T) {
		c := &Metadata{Name: "caps-funcs", Flags: FlagPopupOwner | FlagTouchRightEdge}
		require.True(t, c.Has(FlagPopupOwner))
		require.True(t, c.Has(FlagTouchRightEdge))
		require.False(t, c.Has(FlagTextInput))
	})
}

func TestNodeRect(t *testing.T) {
	ctx, root := rig()
	n := newTestCaption("").BaseWidget()

	n.X, n.Y, n.W, n.H = 10, 20, 30, 40
	root.Add(n)

	require.Equal(t, Pixels(10, 20, 30, 40), NodeRect(n))
	require.True(t, n.Contains(10, 20))
	require.True(t, n.Contains(39, 59))
	require.False(t, n.Contains(40, 59))
	require.False(t, n.Contains(39, 60))

	ctx.FullDirty = false
	ctx.DirtyRect(Pixels(1, 2, 3, 4))
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, Pixels(1, 2, 3, 4), ctx.Dirty[0])
}

func rig() (*Context, *stackFixture) {
	root := newTestStack()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}

	return ctx, root
}
