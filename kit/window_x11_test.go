// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"os"
	"testing"

	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestX11ModsOf(t *testing.T) {
	cases := []struct {
		state uint16
		want  int
	}{
		{0, 0},
		{xproto.KeyButMaskShift, Shift},
		{xproto.KeyButMaskControl, Ctrl},
		{xproto.KeyButMaskMod1, Alt},
		{xproto.KeyButMaskButton1, Button1},
		{
			xproto.KeyButMaskShift | xproto.KeyButMaskControl |
				xproto.KeyButMaskMod1 | xproto.KeyButMaskButton1,
			Shift | Ctrl | Alt | Button1,
		},
		{xproto.KeyButMaskButton2 | xproto.KeyButMaskButton3, 0},
	}
	for _, c := range cases {
		require.Equal(t, c.want, modsOf(c.state), "state %#x", c.state)
	}
}

func TestX11KeysymName(t *testing.T) {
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
		{0xffe1, "Shift_L"},
		{0xffe3, "Control_L"},
		{0xffe9, "Alt_L"},
		{0x01000041, "A"},
		{0xdeadbeef, ""},
	}
	for _, c := range cases {
		require.Equal(t, c.want, keysymName(c.ks), "keysym %#x", uint32(c.ks))
	}
}

func TestX11KeysymText(t *testing.T) {
	require.Equal(t, "a", keysymText('a', 0))
	require.Equal(t, "A", keysymText('A', Shift))
	require.Equal(t, "!", keysymText('!', Shift))
	require.Equal(t, "", keysymText(0xff0d, 0)) // Return is not text
	require.Equal(t, "", keysymText('a', Ctrl)) // Ctrl combinations are not text
	require.Equal(t, "", keysymText(0xff51, 0)) // arrows are not text
	require.Equal(t, "‽", keysymText(0x0100203d, 0))
}

func TestX11KeysymFor(t *testing.T) {
	w := &Window{
		minKeycode: 8,
		keysymsPer: 2,
		// keycode 8: 1/!, keycode 9: a/A, keycode 10: 2/@
		keymap: []xproto.Keysym{'1', '!', 'a', 'A', '2', '@'},
	}
	require.Equal(t, xproto.Keysym('1'), w.keysymFor(8, 0))
	require.Equal(t, xproto.Keysym('!'), w.keysymFor(8, xproto.KeyButMaskShift))
	require.Equal(t, xproto.Keysym('a'), w.keysymFor(9, 0))
	require.Equal(t, xproto.Keysym('A'), w.keysymFor(9, xproto.KeyButMaskShift))
	require.Equal(t, xproto.Keysym('A'), w.keysymFor(9, xproto.KeyButMaskLock))
	require.Equal(t, xproto.Keysym('a'),
		w.keysymFor(9, xproto.KeyButMaskShift|xproto.KeyButMaskLock))
	require.Equal(t, xproto.Keysym(0), w.keysymFor(1, 0))  // below the map
	require.Equal(t, xproto.Keysym(0), w.keysymFor(30, 0)) // above the map
}

func TestX11SupportedNoDisplay(t *testing.T) {
	t.Setenv("DISPLAY", "")
	require.False(t, Supported())
}

func TestX11SupportedLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("no DISPLAY")
	}
	require.True(t, Supported())
}

func TestX11WindowLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	root := NewNode("column")
	ctx := NewContext(root)
	win := NewWindow(ctx, "bui-go test", 64, 64)
	require.NotNil(t, win)
	defer win.Free()

	win.Show()
	win.RenderNow()
	require.True(t, win.IsOpen())
	require.GreaterOrEqual(t, win.Frames(), 1)
	w, h := win.GetSize()
	require.Equal(t, 64, w)
	require.Equal(t, 64, h)
	require.NotZero(t, win.Handle())

	require.False(t, win.GPU())
	win.SetGPU(true)
	require.True(t, win.GPU())

	win.Close()
	require.False(t, win.IsOpen())
}
