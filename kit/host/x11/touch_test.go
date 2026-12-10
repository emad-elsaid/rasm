//go:build linux

// The window's touch seam forwards contacts to its kit context.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestWindowTouchForwards(t *testing.T) {
	pressed := 0
	cls := kit.NewClassFromFuncs(&kit.Funcs{
		Name:  "touchbot",
		Flags: kit.ClsInteractive,
		Press: func(*kit.Node, *kit.InputEvent) int { pressed++; return 1 },
	})
	root := kit.NewNode("column")
	n := kit.NewNodeOfClass(cls)
	root.Add(n)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n.X, n.Y, n.W, n.H = 0, 0, 300, 200

	w := &Window{ctx: ctx}
	require.Equal(t, 0, w.Touch(1, kit.TouchDown, 20, 20, 1000, 0))
	require.Equal(t, 1, w.Touch(1, kit.TouchUp, 20, 20, 1010, 0))
	require.Equal(t, 1, pressed)
	require.Equal(t, 0, (&Window{}).Touch(1, kit.TouchDown, 0, 0, 0, 0))
}
