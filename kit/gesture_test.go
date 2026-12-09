// Tests for the magnify/rotate gesture entry points.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMagnifyReachesTheNodeGesture(t *testing.T) {
	r := drawRig(200, 150)
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 150
	root.X, root.Y, root.W, root.H = 0, 0, 200, 150
	got := float32(0)
	cls := NewClassFromFuncs(&Funcs{Name: "gesture-node", Flags: ClsInteractive,
		Gesture: func(n *Node, e *InputEvent, kind int, amount float32) int {
			if kind == GestureMagnify {
				got = amount
			}
			return 1
		}})
	RegisterClass(cls)
	n := NewNode("gesture-node")
	n.X, n.Y, n.W, n.H = 10, 10, 100, 100
	root.Add(n)
	_ = r

	require.Equal(t, 1, ctx.Magnify(20, 20, 0.25, Shift|Ctrl))
	require.InDelta(t, 0.25, got, 1e-6)

	// a zero amount does nothing
	got = 0
	require.Zero(t, ctx.Rotate(20, 20, 0, 0))
	require.Zero(t, got)
}

func TestGestureRawEvent(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 150
	root.X, root.Y, root.W, root.H = 0, 0, 200, 150
	root.Flags |= NFEvents
	var ref any
	var amount float64
	ctx.Tap = func(e Event) {
		n, kind, r, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = r
		_ = a
		_ = b
		if kind == EvGesture {
			ref, amount = r, a
		}
	}
	require.Equal(t, 1, ctx.Rotate(30, 40, 15, Alt))
	require.Equal(t, "4 2 30 40", ref) // mods Alt=4, kind rotate=2, node-relative pos
	require.InDelta(t, 15.0, amount, 1e-6)
}

func TestNodeEditorMagnifyZooms(t *testing.T) {
	ctx, editor := nodeRig(t, 400, 300)
	ctx.LayoutDirty = true
	ctx.Layout()
	before := ed(editor).zoom
	require.Equal(t, 1, ctx.Magnify(200, 150, 0.5, 0))
	require.NotEqual(t, before, ed(editor).zoom, "the editor gesture zooms")
}
