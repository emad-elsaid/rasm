// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"encoding/binary"
	"os"
	"testing"
	"time"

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
	require.Equal(t, "α", keysymText(0x07e1, 0))
	require.Equal(t, "а", keysymText(0x06c1, 0))
	require.Equal(t, "א", keysymText(0x0ce0, 0))
	require.Equal(t, "ا", keysymText(0x05c7, 0))
	require.Equal(t, "", keysymText(0xfe51, 0)) // a dead key has no text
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

	// XKB groups and AltGr: per=8 means two groups of four levels.
	groups := &Window{
		minKeycode: 8,
		keysymsPer: 8,
		keymap:     []xproto.Keysym{'a', 'A', 0xe1, 0xc1, 'b', 'B', 0xdf, 0x1e9e},
	}
	const group1 = 1 << 13
	require.Equal(t, xproto.Keysym('a'), groups.keysymFor(8, 0))
	require.Equal(t, xproto.Keysym('A'), groups.keysymFor(8, xproto.KeyButMaskShift))
	require.Equal(t, xproto.Keysym(0xe1), groups.keysymFor(8, xproto.KeyButMaskMod5))
	require.Equal(t, xproto.Keysym(0xc1),
		groups.keysymFor(8, xproto.KeyButMaskShift|xproto.KeyButMaskMod5))
	require.Equal(t, xproto.Keysym('b'), groups.keysymFor(8, group1))
	require.Equal(t, xproto.Keysym('B'),
		groups.keysymFor(8, group1|xproto.KeyButMaskShift))
	require.Equal(t, xproto.Keysym(0xdf),
		groups.keysymFor(8, group1|xproto.KeyButMaskMod5))
	require.Equal(t, xproto.Keysym('B'),
		groups.keysymFor(8, group1|xproto.KeyButMaskLock))

	// per=4 with a nonzero group is the common two-groups-by-two-levels layout.
	two := &Window{minKeycode: 8, keysymsPer: 4, keymap: []xproto.Keysym{'a', 'A', 'b', 'B'}}
	require.Equal(t, xproto.Keysym('b'), two.keysymFor(8, group1))
}

func TestX11TimerCap(t *testing.T) {
	w := &Window{timers: make(map[int64]*windowTimer), nextTimer: 1}
	for i := 0; i < maxTimers; i++ {
		require.NotEqual(t, -1, w.Timer(0))
	}
	require.Equal(t, -1, w.Timer(0))
}

func TestX11AutoRepeatRelease(t *testing.T) {
	release := xproto.KeyReleaseEvent{Detail: 38, Time: 100}
	require.True(t, autoRepeatRelease(release, 100, 38))
	require.False(t, autoRepeatRelease(release, 101, 38))
	require.False(t, autoRepeatRelease(release, 100, 39))
}

func TestX11XkbAutoRepeatRequest(t *testing.T) {
	use := xkbUseExtensionRequest(100)
	require.Len(t, use, 8)
	require.Equal(t, byte(100), use[0])
	require.Equal(t, byte(0), use[1])
	require.Equal(t, uint16(2), binary.LittleEndian.Uint16(use[2:]))
	require.Equal(t, uint16(1), binary.LittleEndian.Uint16(use[4:]))

	buf := xkbDetectableAutoRepeatRequest(100)
	require.Len(t, buf, 28)
	require.Equal(t, byte(100), buf[0])
	require.Equal(t, byte(21), buf[1])
	require.Equal(t, uint16(7), binary.LittleEndian.Uint16(buf[2:]))
	require.Equal(t, uint16(0x0100), binary.LittleEndian.Uint16(buf[4:]))
	require.Equal(t, uint32(1), binary.LittleEndian.Uint32(buf[8:]))
	require.Equal(t, uint32(1), binary.LittleEndian.Uint32(buf[12:]))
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
	t.Setenv("BUI_UI_SCALE", "1")
	root := NewNode("column")
	ctx := NewContext(root)
	win := NewWindow(ctx, "bui-go test", 64, 64)
	require.NotNil(t, win)
	defer win.Free()

	win.RenderNow()
	require.Equal(t, 1, win.Frames())
	win.Pump()
	require.Equal(t, 1, win.Frames())
	require.True(t, win.IsOpen())
	w, h := win.GetSize()
	require.Equal(t, 64, w)
	require.Equal(t, 64, h)
	require.NotZero(t, win.Handle())
	win.SetSize(80, 70)
	w, h = win.GetSize()
	require.Equal(t, 80, w)
	require.Equal(t, 70, h)
	win.Show()
	win.Quit()
	win.RunFor(10 * time.Millisecond)
	win.RunFor(10 * time.Millisecond)
	require.True(t, win.IsOpen())

	require.False(t, win.GPU())
	win.SetGPU(true)
	require.True(t, win.GPU())

	win.Close()
	require.False(t, win.IsOpen())
	win.SetSize(10, 10)
	w, h = win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}
