//go:build linux

// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestKeysymName(t *testing.T) {
	t.Run("X11KeysymName", func(t *testing.T) {
		cases := []struct {
			ks   xproto.Keysym
			want string
		}{
			{0xff0d, "Return"},
			{0xff1b, "Escape"},
			{0xff51, "Left"},
			{0xff52, "Up"},
			{0xff53, "Right"},
			{0xff54, "Down"},
			{0xff08, "BackSpace"},
			{0xff09, "Tab"},
			{0xffff, "Delete"},
			{0xff50, "Home"},
			{0xff57, "End"},
			{0xff63, "Insert"},
			{0xff55, "Prior"},
			{0xff56, "Next"},
			{'a', "a"},
			{'A', "A"},
			{'7', "7"},
			{' ', "space"},
			{'!', "exclam"},
			{'-', "minus"},
			{0xffbe, "F1"},
			{0xffc2, "F5"},
			{0xffe0, "F35"},
			{0xfe20, "ISO_Left_Tab"},
			{0xfe03, "ISO_Level3_Shift"},
			{0xfe51, "dead_acute"},
			{0x1008ff12, "XF86AudioMute"},
			{0x07e1, "Greek_alpha"},
			{0x06c1, "Cyrillic_a"},
			{0x0ce0, "hebrew_aleph"},
			{0x05c7, "Arabic_alef"},
			{0xffe1, "Shift_L"},
			{0xffe3, "Control_L"},
			{0xffe9, "Alt_L"},
			{0x01000041, "U0041"}, // X Unicode name
			{0xdeadbeef, ""},
		}
		for _, c := range cases {
			require.Equal(t, c.want, keysymName(c.ks), "keysym %#x", uint32(c.ks))
		}
	})

	t.Run("KeysymNamesFromDatabase", func(t *testing.T) {
		require.Equal(t, "F1", keysymName(0xffbe))
		require.Equal(t, "space", keysymName(' '))
		require.Equal(t, "a", keysymName('a'))
		require.Equal(t, "eacute", keysymName(0x00e9))
		require.Equal(t, "nobreakspace", keysymName(0x00a0))
		require.Equal(t, "XF86AudioRaiseVolume", keysymName(0x1008ff13))
	})
}

func TestKeysymText(t *testing.T) {
	require.Equal(t, "a", keysymText('a', 0))
	require.Equal(t, "A", keysymText('A', kit.Shift))
	require.Equal(t, "!", keysymText('!', kit.Shift))
	require.Equal(t, "", keysymText(0xff0d, 0))     // Return is not text
	require.Equal(t, "", keysymText('a', kit.Ctrl)) // Ctrl combinations are not text
	require.Equal(t, "", keysymText(0xff51, 0))     // arrows are not text

	require.Equal(t, "‽", keysymText(0x0100203d, 0))
	require.Equal(t, "α", keysymText(0x07e1, 0))
	require.Equal(t, "а", keysymText(0x06c1, 0))
	require.Equal(t, "א", keysymText(0x0ce0, 0))
	require.Equal(t, "ا", keysymText(0x05c7, 0))
	require.Equal(t, "", keysymText(0xfe51, 0)) // a dead key has no text
}

func TestKeysymRune(t *testing.T) {
	require.Equal(t, rune(0x0104), keysymRune(0x01a1), "Latin-2 Aogonek")
	require.Equal(t, rune(0x0e01), keysymRune(0x0da1), "Thai ko kai")
	require.Equal(t, '+', keysymRune(0xffab), "KP_Add")
	require.Equal(t, '\t', keysymRune(0xff09), "Tab")
	require.Equal(t, "U00E9", keysymName(0x010000e9), "unnamed Unicode keysym")
}
