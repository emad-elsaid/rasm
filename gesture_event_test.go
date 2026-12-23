// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

type gestureTestClass struct {
	Base
	amount *float32
}

func (c *gestureTestClass) Gesture(_ *input.Event, kind int, amount float32) int {
	if kind == input.GestureMagnify {
		*c.amount = amount
	}

	return 1
}

func TestContext_Magnify(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 150
	root.X, root.Y, root.W, root.H = 0, 0, 200, 150

	got := float32(0)
	cls := &gestureTestClass{
		Meta:   Metadata{Name: "gesture-node", Flags: ClsInteractive},
		amount: &got,
	}

	n := InitBase(cls)

	n.X, n.Y, n.W, n.H = 10, 10, 100, 100
	root.Add(n)

	require.Equal(t, 1, ctx.Magnify(20, 20, 0.25, input.Shift|input.Ctrl))
	require.InDelta(t, 0.25, got, 1e-6)

	// a zero amount does nothing
	got = 0

	require.Zero(t, ctx.Rotate(20, 20, 0, 0))
	require.Zero(t, got)
}
