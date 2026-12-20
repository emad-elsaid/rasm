// SPDX-License-Identifier: GPL-3.0-or-later

package hotkey

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func TestKeyLabel(t *testing.T) {
	key := strings.Repeat("x", 30) + "é" + strings.Repeat("z", 70)
	require.Equal(t, "Ctrl "+key, keyLabel(&rasm.InputEvent{Keysym: key, Mods: rasm.Ctrl}))
	require.Equal(
		t,
		"Ctrl Alt Shift A",
		keyLabel(&rasm.InputEvent{Keysym: "a", Mods: rasm.Ctrl | rasm.Alt | rasm.Shift}),
	)
	require.Equal(t, "Spacebar", keyLabel(&rasm.InputEvent{Keysym: "space"}))
	require.Equal(t, "Page Up", keyLabel(&rasm.InputEvent{Keysym: "Prior"}))
	require.Equal(t, "Esc", keyLabel(&rasm.InputEvent{Keysym: "Escape"}))
	require.Equal(t, "F1", keyLabel(&rasm.InputEvent{Keysym: "F1"}))
	require.True(t, isModifier("Shift_L"))
	require.True(t, isModifier("Control_R"))
	require.False(t, isModifier("a"))
}

func TestHotkeyCapturing(t *testing.T) {
	ctx, _, hk := fieldtest.Layout(t, New("", "", Opt{}))
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.True(t, HotkeyCapturing(hk))
	require.Same(t, hk.BaseWidget(), ctx.Focus)

	// a modifier alone stays in capture
	ctx.Key("", "Shift_L", 0)
	require.True(t, HotkeyCapturing(hk))
	require.Empty(t, hk.Text)

	// a real key labels the combination and leaves capture
	ctx.Key("a", "a", rasm.Ctrl)
	require.False(t, HotkeyCapturing(hk))
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)

	// Escape leaves without changing the shortcut
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.True(t, HotkeyCapturing(hk))
	ctx.Key("", "Escape", 0)
	require.False(t, HotkeyCapturing(hk))
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)
}

func TestHotkey_Activate(t *testing.T) {
	ctx, _, hk := fieldtest.Layout(t, New("", "", Opt{}))
	hk.Text = "Ctrl B"
	require.Equal(t, 1, hk.Key(&rasm.InputEvent{Keysym: "Return"}))
	require.True(t, HotkeyCapturing(hk))
	require.Same(t, hk.BaseWidget(), ctx.Focus)
}

func TestHotkey_Draw(t *testing.T) {
	t.Run("HotkeyDrawStates", func(t *testing.T) {
		ctx, root, hk := fieldtest.Layout(t, New("", "", Opt{}))
		ctx.LayoutDirty = true
		ctx.Layout()

		none := fieldtest.Draw(root)
		require.Greater(t, fieldtest.CountAbove(fieldtest.Renderer.R, hk.X, hk.Y, hk.X+hk.W, hk.Y+hk.H, 150), 0)

		hk.Text = "Ctrl A"
		ctrl := fieldtest.Draw(root)
		require.NotEqual(t, none.Pixels(), ctrl.Pixels())

		hk.capturing = true
		capture := fieldtest.Draw(root)
		require.NotEqual(t, ctrl.Pixels(), capture.Pixels())
	})

	t.Run("HotkeyDrawStatesDiffer", func(t *testing.T) {
		r := fieldtest.Frame(120, 40)
		h := New("", "", Opt{})
		h.X, h.Y, h.W, h.H = 0, 0, 100, 20
		h.Draw(fieldtest.Renderer)
		r2 := fieldtest.Frame(120, 40)
		h.Text = "Ctrl S"
		h.Draw(fieldtest.Renderer)
		require.NotEqual(t, r.Pixels(), r2.Pixels(), "the bound state draws differently")
	})
}

func TestHotkey_Measure(t *testing.T) {
	hk := New("", "", Opt{})
	require.Equal(t, rasm.ClsInteractive|rasm.ClsValue, hk.Meta.Flags)
	w, h := hk.Measure(fieldtest.Renderer)
	require.Equal(t, 6*fieldtest.Renderer.Unit(), w)
	require.Equal(t, fieldtest.Renderer.Unit(), h)
}
