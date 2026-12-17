//go:build linux

// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"encoding/binary"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/internal/livelock"
	"github.com/emad-elsaid/bui-go/kit/shell"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestInstallHostKeepsPreviousHost(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	ctx.Host = kit.HostFuncs{DataFunc: func() any { return "before" }}
	w := &Window{ctx: ctx}
	w.installHost()
	require.Equal(t, "before", w.prevHost.Data(), "Free restores this host")
	require.Same(t, w, ctx.Host.Data().(*Window))
}

func TestX11ModsOf(t *testing.T) {
	cases := []struct {
		state uint16
		want  int
	}{
		{0, 0},
		{xproto.KeyButMaskShift, kit.Shift},
		{xproto.KeyButMaskControl, kit.Ctrl},
		{xproto.KeyButMaskMod1, kit.Alt},
		{xproto.KeyButMaskButton1, kit.Button1},
		{
			xproto.KeyButMaskShift | xproto.KeyButMaskControl |
				xproto.KeyButMaskMod1 | xproto.KeyButMaskButton1,
			kit.Shift | kit.Ctrl | kit.Alt | kit.Button1,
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
		{0x01000041, "U0041"}, // X Unicode name
		{0xdeadbeef, ""},
	}
	for _, c := range cases {
		require.Equal(t, c.want, keysymName(c.ks), "keysym %#x", uint32(c.ks))
	}
}

func TestX11KeysymText(t *testing.T) {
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
	for range maxTimers {
		require.NotEqual(t, -1, w.Timer(0))
	}
	require.Equal(t, -1, w.Timer(0))
}

func TestX11AutoRepeatPeek(t *testing.T) {
	w := &Window{events: make(chan xgb.Event, 1)}
	release := xproto.KeyReleaseEvent{Detail: 38, Time: 100}
	w.events <- xproto.KeyPressEvent{Detail: 38, Time: 100}

	next, ok := w.peekEvent()
	require.True(t, ok)
	kp, ok := next.(xproto.KeyPressEvent)
	require.True(t, ok)
	require.Equal(t, release.Time, kp.Time)
	require.Equal(t, release.Detail, kp.Detail)
	require.Equal(t, kp, w.queued, "the peek leaves the event queued")

	// the release is handled when the next event differs
	w.queued = nil // a consumed peek
	w.events <- xproto.KeyPressEvent{Detail: 39, Time: 100}
	next, _ = w.peekEvent()
	require.NotEqual(t, release.Detail, next.(xproto.KeyPressEvent).Detail)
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
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	win, err := NewWindow("bui-go test", ctx, 64, 64)
	require.NoError(t, err)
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
	require.False(t, win.GPU()) // software presents; the request is only stored

	win.Close()
	require.False(t, win.IsOpen())
	win.SetSize(10, 10)
	w, h = win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestX11ParseXftDPI(t *testing.T) {
	cases := []struct {
		rms  string
		want float64
		ok   bool
	}{
		{"Xft.dpi:\t144\n", 144, true},
		{"*.Xft.dpi: 192\n", 192, true},
		{"Xft.antialias:\t1\nXft.dpi:\t120.0\n", 120, true},
		{"Xft.dpi: \"96\"\n", 96, true},
		{"! Xft.dpi: 300\n", 0, false},
		{"Xft.antialias:\t1\n", 0, false},
		{"Xft.dpi:\n", 0, false},
		{"Xft.dpi: nope\n", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		v, ok := parseXftDPI(c.rms)
		require.Equal(t, c.ok, ok, "%q", c.rms)
		if c.ok {
			require.InDelta(t, c.want, v, 1e-9, "%q", c.rms)
		}
	}
}

func TestX11DisplayScalePrecedence(t *testing.T) {
	t.Setenv("BUI_UI_SCALE", "1.5")
	require.Equal(t, float32(1.5), displayScale(nil, nil))
	t.Setenv("BUI_UI_SCALE", "bad")
	require.Equal(t, float32(1), displayScale(nil, nil))
	t.Setenv("BUI_UI_SCALE", "")
	require.Equal(t, float32(1), displayScale(nil, nil))
}

func TestX11ApplySizeHints(t *testing.T) {
	const (
		flags = 0
		minW  = 5
		minH  = 6
		maxW  = 7
		maxH  = 8
	)

	t.Run("minsize", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("minsize", 120, 90, 2, 64, 64, h)
		require.Equal(t, int32(sizeHintPMinSize), h[flags])
		require.Equal(t, int32(240), h[minW])
		require.Equal(t, int32(180), h[minH])
		require.Zero(t, h[maxW])
	})

	t.Run("maxsize", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("maxsize", 200, 150, 1, 64, 64, h)
		require.Equal(t, int32(sizeHintPMaxSize), h[flags])
		require.Equal(t, int32(200), h[maxW])
		require.Equal(t, int32(150), h[maxH])
		require.Zero(t, h[minW])
	})

	t.Run("resizable both", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 1, 1, 1, 64, 64, h)
		require.Zero(t, h[flags])
	})

	t.Run("resizable height only", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 1, 0, 1, 80, 90, h)
		require.Equal(t, int32(sizeHintPMinSize|sizeHintPMaxSize), h[flags])
		require.Equal(t, int32(1), h[minW])
		require.Equal(t, int32(1<<15), h[maxW])
		require.Equal(t, int32(90), h[minH])
		require.Equal(t, int32(90), h[maxH])
	})

	t.Run("fixed", func(t *testing.T) {
		h := make([]int32, 18)
		applySizeHints("resizable", 0, 0, 1, 80, 90, h)
		require.Equal(t, int32(80), h[minW])
		require.Equal(t, int32(80), h[maxW])
		require.Equal(t, int32(90), h[minH])
		require.Equal(t, int32(90), h[maxH])
	})
}

func TestX11WMStateClamp(t *testing.T) {
	require.Equal(t, 0, wmState(-1))
	require.Equal(t, 0, wmState(0))
	require.Equal(t, 1, wmState(1))
	require.Equal(t, 2, wmState(2.9))
	require.Equal(t, 3, wmState(3))
	require.Equal(t, 3, wmState(9))
}

func TestX11OpacityValue(t *testing.T) {
	v, ok := opacityValue(0.5)
	require.True(t, ok)
	require.Equal(t, uint32(0x80000000), v)

	v, ok = opacityValue(0)
	require.True(t, ok)
	require.Zero(t, v)

	v, ok = opacityValue(-2)
	require.True(t, ok)
	require.Zero(t, v)

	_, ok = opacityValue(1)
	require.False(t, ok)
	_, ok = opacityValue(3)
	require.False(t, ok)
}

func TestX11MotifHintBytes(t *testing.T) {
	shown := motifHintBytes(true)
	require.Len(t, shown, 16)
	require.Equal(t, uint32(1<<1), binary.LittleEndian.Uint32(shown[0:]))
	require.Equal(t, uint32(1), binary.LittleEndian.Uint32(shown[8:]))
	hidden := motifHintBytes(false)
	require.Zero(t, binary.LittleEndian.Uint32(hidden[8:]))
}

func TestX11FindARGBVisual(t *testing.T) {
	screen := xproto.ScreenInfo{AllowedDepths: []xproto.DepthInfo{
		{Depth: 24, Visuals: []xproto.VisualInfo{{VisualId: 0x24, Class: xproto.VisualClassTrueColor}}},
		{Depth: 32, Visuals: []xproto.VisualInfo{{VisualId: 0x32, Class: xproto.VisualClassTrueColor}}},
	}}
	vi, ok := findARGBVisual(&screen)
	require.True(t, ok)
	require.Equal(t, xproto.Visualid(0x32), vi.VisualId)

	screen.AllowedDepths = screen.AllowedDepths[:1]
	_, ok = findARGBVisual(&screen)
	require.False(t, ok)

	screen.AllowedDepths = []xproto.DepthInfo{{Depth: 32, Visuals: []xproto.VisualInfo{
		{VisualId: 0x33, Class: xproto.VisualClassDirectColor},
	}}}
	_, ok = findARGBVisual(&screen)
	require.False(t, ok)
}

func TestX11ClipboardTimeout(t *testing.T) {
	old := clipTimeout
	clipTimeout = 10 * time.Millisecond
	t.Cleanup(func() { clipTimeout = old })

	req := &clipRequest{done: make(chan struct{})}
	w := &Window{clipReq: req}
	w.clipAwait(req)
	require.Nil(t, w.clipReq)
	require.False(t, req.ok)
}

func TestX11WakeKeepAliveStopCheck(t *testing.T) {
	saveHost(t)
	calls := 0
	require.True(t, WakeInit(func() { calls++ }))
	SetKeepAlive(true)
	require.True(t, KeepAlive())
	stop := func() bool { return true }
	SetStopCheck(stop)
	require.NotNil(t, StopCheck())

	w := &Window{}
	Wake()
	Wake() // coalesced
	w.drainWake()
	require.Equal(t, 1, calls)
	w.drainWake()
	require.Equal(t, 1, calls)

	WakeInit(nil)
	SetKeepAlive(false)
	SetStopCheck(nil)
	drainHostWakeForTest()
}

func TestX11RunKeepAliveStopCheck(t *testing.T) {
	saveHost(t)
	fired := 0
	w := &Window{
		xid:    1,
		events: make(chan xgb.Event),
		wake:   make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: kit.WindowCallbacks{OnTimer: func(any, kit.HostWindow, int) { fired++ }},
	}
	SetKeepAlive(true)
	SetStopCheck(func() bool { return true })
	done := make(chan struct{})
	go func() {
		w.Run()
		close(done)
	}()
	Wake() // a turn, then the stop check
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("keep-alive Run did not stop")
	}
	require.Equal(t, 1, fired)
	SetKeepAlive(false)
	SetStopCheck(nil)
	drainHostWakeForTest()
}

func TestX11WMGetNoWindow(t *testing.T) {
	saveHost(t)
	hostMu.Lock()
	hostScreenW, hostScreenH, hostScale = 1920, 1080, 1.25
	hostMu.Unlock()

	var nilWin *Window
	w, h, ok := nilWin.WMGet("screen")
	require.True(t, ok)
	require.Equal(t, float64(1920), w)
	require.Equal(t, float64(1080), h)

	s, _, ok := nilWin.WMGet("scale")
	require.True(t, ok)
	require.Equal(t, 1.25, s)
	_, _, ok = nilWin.WMGet("pointer")
	require.False(t, ok)
}

func saveHost(t *testing.T) {
	hostMu.Lock()
	kw, ks, kc, kq := hostKeepAlive, hostStop, hostWakeCB, hostQuit
	sw, sh, sc := hostScreenW, hostScreenH, hostScale
	hostMu.Unlock()
	t.Cleanup(func() {
		hostMu.Lock()
		hostKeepAlive, hostStop, hostWakeCB, hostQuit = kw, ks, kc, kq
		hostScreenW, hostScreenH, hostScale = sw, sh, sc
		hostMu.Unlock()
		drainHostWakeForTest()
	})
}

func drainHostWakeForTest() {
	select {
	case <-hostWake:
	default:
	}
}

func getPropertyU32(t *testing.T, conn *xgb.Conn, xid xproto.Window, prop xproto.Atom) []uint32 {
	t.Helper()
	reply, err := xproto.GetProperty(conn, false, xid, prop, xproto.AtomAny, 0, 64).Reply()
	require.NoError(t, err)
	require.NotNil(t, reply)

	var out []uint32
	for i := 0; (i+1)*4 <= len(reply.Value); i++ {
		out = append(out, binary.LittleEndian.Uint32(reply.Value[i*4:]))
	}

	return out
}

func hasWindowManager(conn *xgb.Conn, root xproto.Window) bool {
	atom, err := internAtom(conn, "_NET_SUPPORTING_WM_CHECK")
	if err != nil {
		return false
	}
	reply, err := xproto.GetProperty(conn, false, root, atom, xproto.AtomWindow, 0, 1).Reply()

	return err == nil && reply != nil && len(reply.Value) >= 4
}

// waitViewable waits for the window manager/asynchronous map, instead of
// assuming a fixed sleep is enough on a loaded machine.
func waitViewable(t *testing.T, w *Window) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)

	for {
		attrs, err := xproto.GetWindowAttributes(w.conn, w.xid).Reply()
		if err == nil && attrs != nil && attrs.MapState == xproto.MapStateViewable {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("window did not become viewable: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestX11WMLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("wm test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	t.Run("pos", func(t *testing.T) {
		win.WM("pos", 40, 30)
		geo, err := xproto.GetGeometry(win.conn, xproto.Drawable(win.Handle())).Reply()
		require.NoError(t, err)
		// A running manager may own placement; outside one the move must stick.
		if geo.X != 40 || geo.Y != 30 {
			require.True(t, hasWindowManager(win.conn, win.screen.Root),
				"pos ignored without a window manager")
		}
	})

	t.Run("size hints", func(t *testing.T) {
		win.WM("minsize", 120, 90)
		h := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
		require.Len(t, h, 18)
		require.NotZero(t, h[0]&sizeHintPMinSize)
		require.Equal(t, uint32(120), h[5])
		require.Equal(t, uint32(90), h[6])

		win.WM("maxsize", 200, 150)
		h = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
		require.NotZero(t, h[0]&sizeHintPMaxSize)
		require.Equal(t, uint32(200), h[7])
		require.Equal(t, uint32(150), h[8])

		win.WM("resizable", 0, 1)
		h = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), xproto.AtomWmNormalHints)
		require.Equal(t, uint32(64), h[5])
		require.Equal(t, uint32(64), h[7])
		require.Equal(t, uint32(1), h[6])
		require.Equal(t, uint32(1<<15), h[8])
	})

	t.Run("override", func(t *testing.T) {
		win.WM("override", 1, 0)
		m := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.motifHints)
		require.Len(t, m, 4)
		require.Equal(t, uint32(1<<1), m[0])
		require.Zero(t, m[2])
		win.WM("override", 0, 0)
		m = getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.motifHints)
		require.Equal(t, uint32(1), m[2])
	})

	t.Run("alpha", func(t *testing.T) {
		win.WM("alpha", 0.5, 0)
		o := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.netWmOpacity)
		require.Len(t, o, 1)
		require.Equal(t, uint32(0x80000000), o[0])
		win.WM("alpha", 1, 0)
		reply, err := xproto.GetProperty(win.conn, false, xproto.Window(win.Handle()),
			win.atoms.netWmOpacity, xproto.AtomAny, 0, 4).Reply()
		require.NoError(t, err)
		require.Empty(t, reply.Value)
	})

	t.Run("topmost pre-map", func(t *testing.T) {
		win.WM("topmost", 1, 0)
		states := getPropertyU32(t, win.conn, xproto.Window(win.Handle()), win.atoms.netWmState)
		require.Contains(t, states, uint32(win.atoms.stateAbove))
	})

	t.Run("state get", func(t *testing.T) {
		data := make([]byte, 8)
		binary.LittleEndian.PutUint32(data[0:], uint32(win.atoms.stateMaxHorz))
		binary.LittleEndian.PutUint32(data[4:], uint32(win.atoms.stateMaxVert))
		xproto.ChangeProperty(win.conn, xproto.PropModeReplace, xproto.Window(win.Handle()),
			win.atoms.netWmState, xproto.AtomAtom, 32, 2, data)
		state, _, ok := win.WMGet("state")
		require.True(t, ok)
		require.Equal(t, float64(3), state)
	})

	t.Run("queries", func(t *testing.T) {
		w, h, ok := win.WMGet("screen")
		require.True(t, ok)
		require.Greater(t, w, float64(0))
		require.Greater(t, h, float64(0))

		scale, _, ok := win.WMGet("scale")
		require.True(t, ok)
		require.Equal(t, float64(1), scale)

		_, _, ok = win.WMGet("pointer")
		require.True(t, ok)
		_, _, ok = win.WMGet("pos")
		require.True(t, ok)
		_, _, ok = win.WMGet("nonsense")
		require.False(t, ok)

		win.WM("lift", 0, 0)
		win.WM("lower", 0, 0)
		win.WM("focus", 0, 0)
		require.True(t, win.IsOpen())
	})

	t.Run("transparent", func(t *testing.T) {
		if _, ok := findARGBVisual(win.screen); !ok {
			t.Skip("no 32-bit ARGB visual")
		}
		win.Show()
		waitViewable(t, win)
		before := win.Handle()
		win.WM("transparent", 1, 0)
		require.NotEqual(t, before, win.Handle())
		waitViewable(t, win)

		win.mu.Lock()
		depth := win.depth
		win.mu.Unlock()
		require.Equal(t, 32, depth)
		require.True(t, win.Raster().Alpha())
		// The 32-bit PutImage path presents a mapped ARGB window.
		win.Show()
		win.RenderNow()
		require.True(t, win.IsOpen())
		require.Greater(t, win.Frames(), 0)

		win.WM("transparent", 0, 0)
		win.mu.Lock()
		depth = win.depth
		win.mu.Unlock()
		require.Equal(t, 24, depth)
		require.False(t, win.Raster().Alpha())
	})
}

// serveTestSelection owns CLIPBOARD on its own connection and answers requests.
func serveTestSelection(t *testing.T, text string, none bool) (*xgb.Conn, xproto.Window) {
	t.Helper()
	conn, err := xgb.NewConn()
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	screen := xproto.Setup(conn).DefaultScreen(conn)
	xid, err := xproto.NewWindowId(conn)
	require.NoError(t, err)
	xproto.CreateWindow(conn, 0, xid, screen.Root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOutput, 0, 0, nil)
	clipboard, err := internAtom(conn, "CLIPBOARD")
	require.NoError(t, err)
	utf8, err := internAtom(conn, "UTF8_STRING")
	require.NoError(t, err)
	xproto.SetSelectionOwner(conn, xid, clipboard, xproto.TimeCurrentTime)
	conn.Sync()

	go func() {
		for {
			ev, err := conn.WaitForEvent()
			if ev == nil || err != nil {
				return
			}
			rq, ok := ev.(xproto.SelectionRequestEvent)
			if !ok {
				continue
			}
			notify := xproto.SelectionNotifyEvent{
				Time: rq.Time, Requestor: rq.Requestor, Selection: rq.Selection,
				Target: rq.Target, Property: rq.Property,
			}
			if rq.Target == utf8 || rq.Target == xproto.AtomString {
				if none {
					notify.Property = xproto.AtomNone
				} else {
					xproto.ChangeProperty(conn, xproto.PropModeReplace, rq.Requestor, rq.Property,
						rq.Target, 8, uint32(len(text)), []byte(text))
				}
			} else {
				notify.Property = xproto.AtomNone
			}
			xproto.SendEvent(conn, false, rq.Requestor, 0, string(notify.Bytes()))
			conn.Sync()
		}
	}()

	return conn, xid
}

func TestX11ClipboardExternalLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	ctx := kit.NewContext(column.New(column.Opt{}))
	ctx.ClipboardSet("") // another test's fallback must not satisfy the read
	win, err := NewWindow("clip test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	hconn, hxid := serveTestSelection(t, "from outside", false)
	// the C waits 300 ms for the owner; another client can take the selection
	// between the set and the read, so take it back and retry
	var got string
	deadline := time.Now().Add(2 * time.Second)

	for {
		if r, err := xproto.GetSelectionOwner(hconn, win.atoms.clipboard).Reply(); err == nil && r.Owner != hxid {
			xproto.SetSelectionOwner(hconn, hxid, win.atoms.clipboard, xproto.TimeCurrentTime)
			hconn.Sync()
		}
		if got = ctx.ClipboardGet(); got == "from outside" {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Equal(t, "from outside", got)

	ctx.ClipboardSet("owned text")
	require.Equal(t, "owned text", ctx.ClipboardGet())
}

func TestX11ClipboardNoneLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("clip none test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	serveTestSelection(t, "", true)
	start := time.Now()
	text, ok := win.readClipboard()
	require.False(t, ok)
	require.Empty(t, text)
	// A None answer wakes the wait; it does not sit out the 300 ms fallback.
	require.Less(t, time.Since(start), clipTimeout)
}

func TestKeysymNamesFromDatabase(t *testing.T) {
	require.Equal(t, "F1", keysymName(0xffbe))
	require.Equal(t, "space", keysymName(' '))
	require.Equal(t, "a", keysymName('a'))
	require.Equal(t, "eacute", keysymName(0x00e9))
	require.Equal(t, "nobreakspace", keysymName(0x00a0))
	require.Equal(t, "XF86AudioRaiseVolume", keysymName(0x1008ff13))
}

func TestRenderIfPendingHonorsFrameDue(t *testing.T) {
	w := &Window{renderPending: true, full: true, frameDue: time.Now().Add(time.Minute)}
	w.renderIfPending()
	require.True(t, w.renderPending, "a frame before its due time stays pending")

	w.mu.Lock()
	w.frameDue = time.Now().Add(-time.Millisecond)
	w.mu.Unlock()
	w.renderIfPending()
	require.False(t, w.renderPending, "a due frame renders (xid 0 returns early)")
}

func TestRequestFrameKeepsFrameDue(t *testing.T) {
	due := time.Now().Add(time.Second)
	w := &Window{frameDue: due}
	w.RequestFrame(true)
	require.Equal(t, due, w.frameDue, "the C leaves frame_due to the render")
	require.True(t, w.wantFrame)
	require.True(t, w.renderPending)
}

func TestRenderKeepsWantFrameWithoutCallback(t *testing.T) {
	w := &Window{wantFrame: true}
	w.render(true) // xid 0 returns before drawing
	require.True(t, w.wantFrame, "without on_frame the request stays, as the C")
}

func TestWindowHostDataLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("host data", ctx, 32, 32)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()
	require.Same(t, win, ctx.HostData().(*Window), "BK_window_new installs the window as host data")
}

func TestKeysymTranslationCoverage(t *testing.T) {
	require.Equal(t, rune(0x0104), keysymRune(0x01a1), "Latin-2 Aogonek")
	require.Equal(t, rune(0x0e01), keysymRune(0x0da1), "Thai ko kai")
	require.Equal(t, '+', keysymRune(0xffab), "KP_Add")
	require.Equal(t, '\t', keysymRune(0xff09), "Tab")
	require.Equal(t, "U00E9", keysymName(0x010000e9), "unnamed Unicode keysym")
}

func TestKeysymForLevelFallbacks(t *testing.T) {
	w := &Window{keysymsPer: 2, minKeycode: 8, keymap: []xproto.Keysym{
		0, 0, // keycode 8
		0xff53, 0, // keycode 9: Right, no shifted level
	}}
	require.Equal(t, xproto.Keysym(0xff53), w.keysymFor(9, xproto.KeyButMaskShift),
		"a one-level key ignores kit.Shift")
	require.Equal(t, xproto.Keysym(0xff53), w.keysymFor(9, 0))

	w = &Window{keysymsPer: 2, minKeycode: 8, keymap: []xproto.Keysym{
		0, 0,
		0xff9d, 0xffb1, // KP_End / KP_1
	}}
	require.Equal(t, xproto.Keysym(0xffb1), w.keysymFor(9, xproto.KeyButMaskMod2),
		"NumLock selects the keypad level")
	require.Equal(t, xproto.Keysym(0xff9d), w.keysymFor(9, 0))
	require.Equal(t, xproto.Keysym(0xff9d), w.keysymFor(9, xproto.KeyButMaskShift),
		"kit.Shift is ignored on the keypad")

	// NumLock must not shift an ordinary letter/digit key
	w = &Window{keysymsPer: 2, minKeycode: 8, keymap: []xproto.Keysym{
		0, 0,
		'a', 'A',
	}}
	require.Equal(t, xproto.Keysym('a'), w.keysymFor(9, xproto.KeyButMaskMod2))
	require.Equal(t, xproto.Keysym('A'), w.keysymFor(9, xproto.KeyButMaskShift))
}

func TestKeysymForManyGroups(t *testing.T) {
	// the live :1 layout: five groups of two levels
	w := &Window{minKeycode: 8, keysymsPer: 10, keymap: []xproto.Keysym{
		'a', 'A', 'b', 'B', 'c', 'C', 'd', 'D', 'e', 'E',
	}}
	const group = 1 << 13
	require.Equal(t, xproto.Keysym('a'), w.keysymFor(8, 0))
	require.Equal(t, xproto.Keysym('A'), w.keysymFor(8, xproto.KeyButMaskShift))
	require.Equal(t, xproto.Keysym('b'), w.keysymFor(8, group))
	require.Equal(t, xproto.Keysym('B'), w.keysymFor(8, group|xproto.KeyButMaskShift))
}

func TestKeysymForGroupOutOfRange(t *testing.T) {
	// per=8 with group 3 inferred stride 4 reaches per: must not panic
	w := &Window{minKeycode: 248, keysymsPer: 8, keymap: make([]xproto.Keysym, 8*8)}
	w.keymap[0] = 'a'
	const group3 = 3 << 13
	require.NotPanics(t, func() { _ = w.keysymFor(255, group3) })
}

func TestKeysymForAltGrOnTwoLevelGroups(t *testing.T) {
	// per=10 is five groups of two levels: Mod5 must not reach a third level
	w := &Window{minKeycode: 8, keysymsPer: 10, keymap: []xproto.Keysym{
		'q', 'Q', 'w', 'W', 'e', 'E', 'r', 'R', 't', 'T',
	}}
	require.Equal(t, xproto.Keysym('q'), w.keysymFor(8, xproto.KeyButMaskMod5))
	require.Equal(t, xproto.Keysym('Q'),
		w.keysymFor(8, xproto.KeyButMaskShift|xproto.KeyButMaskMod5))
	const group1 = 1 << 13
	require.Equal(t, xproto.Keysym('w'), w.keysymFor(8, group1|xproto.KeyButMaskMod5))
}

func TestWMGetWithoutWindowLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	hostMu.Lock()
	oldW, oldH, oldS := hostScreenW, hostScreenH, hostScale
	hostScreenW, hostScreenH = 0, 0
	hostDisplayOnce = sync.Once{}
	hostMu.Unlock()
	defer func() {
		hostMu.Lock()
		hostScreenW, hostScreenH, hostScale = oldW, oldH, oldS
		hostMu.Unlock()
	}()
	w, h, ok := (*Window)(nil).WMGet("screen")
	require.True(t, ok)
	require.Greater(t, w, float64(0))
	require.Greater(t, h, float64(0))
}

func TestPumpTurnsEveryWindowLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	a, err := NewWindow("pump a", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)

	b, err := NewWindow("pump b", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)
	require.NotNil(t, a)
	require.NotNil(t, b)
	defer a.Free()
	defer b.Free()

	a.Show()
	b.Show()
	require.Equal(t, 2, a.Pump(), "the process open-window count")
}

func captureWindow(t *testing.T, win *Window, width, height int) []uint32 {
	t.Helper()
	reply, err := xproto.GetImage(win.conn, xproto.ImageFormatZPixmap, xproto.Drawable(win.xid),
		0, 0, uint16(width), uint16(height), ^uint32(0)).Reply()
	require.NoError(t, err)
	require.NotNil(t, reply)
	require.GreaterOrEqual(t, len(reply.Data), width*height*4)

	out := make([]uint32, width*height)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(reply.Data[i*4:]) & 0x00FFFFFF
	}

	return out
}

func TestX11PresentDamageLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("", button.Opt{})
	child.Text = "A"
	root.Add(child)
	ctx := kit.NewContext(root)

	win, err := NewWindow("present test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	win.Show()
	waitViewable(t, win)
	win.RenderNow()

	compare := func() {
		got := captureWindow(t, win, 64, 64)

		want := win.raster.Pixels()
		for i := range want {
			if got[i] != want[i]&0x00FFFFFF {
				t.Fatalf("pixel %d: window %#x, raster %#x", i, got[i], want[i]&0x00FFFFFF)
			}
		}
	}
	compare()

	// a partial redraw must not leave stale pixels
	child.Text = "B"
	child.Invalidate()
	win.RenderNow()
	compare()
}

func TestTwoWindowRendersLive(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	t.Setenv("BUI_UI_SCALE", "1")
	mk := func(title string) *Window {
		root := column.New(column.Opt{}).BaseWidget()
		b := button.New("", button.Opt{})
		b.Text = title
		root.Add(b)
		w, err := NewWindow(title, kit.NewContext(root), 48, 48)
		require.NoError(t, err)
		require.NotNil(t, w)
		w.Show()

		return w
	}
	a, b := mk("race a"), mk("race b")
	defer a.Free()
	defer b.Free()
	done := make(chan struct{}, 2)
	go func() {
		a.RunFor(50 * time.Millisecond)
		done <- struct{}{}
	}()
	go func() {
		b.RunFor(50 * time.Millisecond)
		done <- struct{}{}
	}()
	<-done
	<-done
}

func TestNewWindowReturnsConnectError(t *testing.T) {
	t.Setenv("DISPLAY", "")
	_, err := NewWindow("no display", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.Error(t, err)
	require.Contains(t, err.Error(), "x11:")
}

type touchbot struct {
	kit.Base
	pressed *int
}

func (*touchbot) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "touchbot", Flags: kit.ClsInteractive}
}

func (c *touchbot) Press(*kit.InputEvent) int {
	*c.pressed++

	return 1
}

func TestWindowTouchForwards(t *testing.T) {
	pressed := 0
	widget := &touchbot{pressed: &pressed}
	root := column.New(column.Opt{}).BaseWidget()
	n := kit.InitBase(widget)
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

func TestWindowSatisfiesHostWindow(t *testing.T) {
	var win kit.HostWindow = &Window{}
	require.NotNil(t, win)
	require.False(t, win.IsOpen())
	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestHostWindowCallbackReceivesContract(t *testing.T) {
	var got kit.HostWindow
	w := &Window{
		xid:    1,
		events: make(chan xgb.Event),
		wake:   make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: kit.WindowCallbacks{OnTimer: func(_ any, win kit.HostWindow, id int) {
			require.Equal(t, 1, id)
			got = win
		}},
	}
	w.runDueTimers()
	require.Same(t, w, got)
}

func TestWindowSetProgressUnsupported(t *testing.T) {
	win := &Window{}
	require.False(t, shell.WindowSetProgress(nil, shell.ProgressNormal, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressNone-1, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressError+1, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressNormal, 0.5))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressIndeterminate, float32(math.NaN())))
	require.False(t, shell.WindowSetProgress(win, shell.ProgressError, 2))
}

func TestMain(m *testing.M) {
	_ = os.Setenv("BUI_GPU", "software")
	release := livelock.Acquire()
	code := m.Run()
	release()
	os.Exit(code)
}
