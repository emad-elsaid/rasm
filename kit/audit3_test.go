//go:build !noanim

// Regression tests for the final whole-port audit (kit core).
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnimationsOffEnablesReducedMotion(t *testing.T) {
	defer SetAnimations(true)
	AnimSetReducedMotion(false)
	SetAnimations(false)
	require.True(t, AnimReducedMotion())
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

func TestSetThemeEmptyIsUnknown(t *testing.T) {
	require.ErrorIs(t, SetTheme(""), ErrUnknownTheme)
}

func TestEmptyClipboardPasteClearsSelection(t *testing.T) {
	ctx := NewContext(nil)
	ctx.ClipboardSet("")
	te := NewTextEdit("abc", true) // all selected
	TeKey(te, ctx, "", "v", Ctrl)
	require.Equal(t, "", te.Text)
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

func TestEvalNumberWrapper(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.28318, v, 1e-4)
	_, ok = EvalNumber("nope(")
	require.False(t, ok)
}
