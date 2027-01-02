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
	ctx, _, hk := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&Hotkey{}))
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

func TestHotkey_Key(t *testing.T) {
	t.Run("capture started before mount cannot clear another focus", func(t *testing.T) {
		hk, next := rasm.Init(&Hotkey{}), rasm.Init(&Hotkey{})
		hk.Activate()

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{hk, next}}), 240, 120)
		defer s.Close()

		next.Activate()
		hk.Key(&input.Event{Keysym: "Escape"})
		require.False(t, Capturing(hk))
		require.Same(t, next.BaseWidget(), s.Ctx.Focus)
	})

	t.Run("change callback starts another capture", func(t *testing.T) {
		hk, next := rasm.Init(&Hotkey{}), rasm.Init(&Hotkey{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{hk, next}}), 240, 120)

		defer s.Close()

		hk.On = func(rasm.Event) {
			require.False(t, Capturing(hk))
			require.Nil(t, s.Ctx.Focus)
			next.Activate()
		}
		hk.Activate()
		s.Key("a", "a", 0)
		require.Same(t, next.BaseWidget(), s.Ctx.Focus)
	})
}

func TestHotkey_Activate(t *testing.T) {
	ctx, _, hk := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&Hotkey{}))

	hk.Text = "Ctrl B"
	require.Equal(t, 1, hk.Key(&input.Event{Keysym: "Return"}))
	require.True(t, Capturing(hk))
	require.Same(t, hk.BaseWidget(), ctx.Focus)
}

func TestHotkey_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()

	t.Run("HotkeyDrawStates", func(t *testing.T) {
		ctx, root, hk := coretest.LayoutField(t, rasm.Init(&column.Column{}), rasm.Init(&Hotkey{}))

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
		h := rasm.Init(&Hotkey{})

		rasm.Arrange(h, 0, 0, 100, 20, rd)
		rasm.DrawTree(h, rd)

		r2 := coretest.Frame(rd, 120, 40)

		h.Text = "Ctrl S"
		rasm.DrawTree(h, rd)
		require.NotEqual(t, r.Pixels(), r2.Pixels(), "the bound state draws differently")
	})
}

func TestHotkey_Layout(t *testing.T) {
	rd := rasm.NewRenderer()

	hk := rasm.Init(&Hotkey{})
	require.Equal(t, rasm.FlagInteractive|rasm.FlagBoundedTree, hk.Meta.Flags)

	w, h := hk.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	require.InDelta(t, 6*rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)

	rd.TextScale = 2
	hk.Label, hk.Text = "Save", "Ctrl+S"
	w, _ = hk.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})

	measured, _ := hk.caption.LineSize(rd, "Save: Ctrl+S")
	require.GreaterOrEqual(t, w, measured+2*rd.LayoutPad())

	hk.capturing = true
	w, _ = hk.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})
	measured, _ = hk.caption.LineSize(rd, "Save: Press a key")
	require.GreaterOrEqual(t, w, measured+2*rd.LayoutPad())
}
