// SPDX-License-Identifier: GPL-3.0-or-later

package hotkey

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestKeyLabel(t *testing.T) {
	key := strings.Repeat("x", 30) + "é" + strings.Repeat("z", 70)
	require.Equal(t, "Ctrl "+key, keyLabel(&input.Event{Keysym: key, Mods: input.Ctrl}))
	require.Equal(
		t,
		"Ctrl Alt Shift A",
		keyLabel(&input.Event{Keysym: "a", Mods: input.Ctrl | input.Alt | input.Shift}),
	)
	require.Equal(t, "Spacebar", keyLabel(&input.Event{Keysym: "space"}))
	require.Equal(t, "Page Up", keyLabel(&input.Event{Keysym: "Prior"}))
	require.Equal(t, "Esc", keyLabel(&input.Event{Keysym: "Escape"}))

	require.Equal(t, "F1", keyLabel(&input.Event{Keysym: "F1"}))
	require.True(t, isModifier("Shift_L"))
	require.True(t, isModifier("Control_R"))
	require.False(t, isModifier("a"))
}

func TestCapturing(t *testing.T) {
	ctx, _, hk := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.True(t, Capturing(hk))
	require.Same(t, hk.BaseWidget(), ctx.Focus)

	// a modifier alone stays in capture
	ctx.Key("", "Shift_L", 0)
	require.True(t, Capturing(hk))
	require.Empty(t, hk.Text)

	// a real key labels the combination and leaves capture
	ctx.Key("a", "a", input.Ctrl)
	require.False(t, Capturing(hk))
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)

	// Escape leaves without changing the shortcut
	ctx.Press(hk.X+hk.W/2, hk.Y+hk.H/2, 0)
	require.True(t, Capturing(hk))
	ctx.Key("", "Escape", 0)
	require.False(t, Capturing(hk))
	require.Nil(t, ctx.Focus)
	require.Equal(t, "Ctrl A", hk.Text)
}

func TestHotkey_Activate(t *testing.T) {
	ctx, _, hk := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

	hk.Text = "Ctrl B"
	require.Equal(t, 1, hk.Key(&input.Event{Keysym: "Return"}))
	require.True(t, Capturing(hk))
	require.Same(t, hk.BaseWidget(), ctx.Focus)
}

func TestHotkey_Draw(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("HotkeyDrawStates", func(t *testing.T) {
		ctx, root, hk := coretest.LayoutField(t, column.New(column.Opt{}), New("", "", Opt{}))

		ctx.LayoutDirty = true
		ctx.Layout()

		none := coretest.Draw(rd, root)

		require.Positive(t, coretest.CountAbove(rd.R, hk.X, hk.Y, hk.X+hk.W, hk.Y+hk.H, 150))

		hk.Text = "Ctrl A"

		ctrl := coretest.Draw(rd, root)
		require.NotEqual(t, none.Pixels(), ctrl.Pixels())

		hk.capturing = true

		capture := coretest.Draw(rd, root)
		require.NotEqual(t, ctrl.Pixels(), capture.Pixels())
	})

	t.Run("HotkeyDrawStatesDiffer", func(t *testing.T) {
		r := coretest.Frame(rd, 120, 40)
		h := New("", "", Opt{})

		rasm.Arrange(h, 0, 0, 100, 20, rd)
		rasm.DrawTree(h, rd)

		r2 := coretest.Frame(rd, 120, 40)

		h.Text = "Ctrl S"
		rasm.DrawTree(h, rd)
		require.NotEqual(t, r.Pixels(), r2.Pixels(), "the bound state draws differently")
	})
}

func TestHotkey_Measure(t *testing.T) {
	rd := rasm.NewRenderer()

	hk := New("", "", Opt{})
	require.Equal(t, rasm.ClsInteractive|rasm.ClsValue, hk.Meta.Flags)

	w, h := hk.Measure(rd)
	require.InDelta(t, 6*rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
}
