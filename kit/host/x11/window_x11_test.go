//go:build linux

// X11 host mapping tests; live ones need DISPLAY.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"encoding/binary"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/host/selection"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	"github.com/emad-elsaid/bui-go/kit/host/internal/livelock"
	"github.com/emad-elsaid/bui-go/kit/shell"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestWindow_InstallHost(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	ctx.Host = kit.HostFuncs{DataFunc: func() any { return "before" }}
	w := &Window{ctx: ctx}
	w.installHost()
	require.Equal(t, "before", w.prevHost.Data(), "Free restores this host")
	require.Same(t, w, ctx.Host.Data().(*Window))
}

func TestModsOf(t *testing.T) {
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

func TestWindow_KeysymFor(t *testing.T) {
	t.Run("X11KeysymFor", func(t *testing.T) {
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
	})

	t.Run("KeysymForLevelFallbacks", func(t *testing.T) {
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
	})

	t.Run("KeysymForManyGroups", func(t *testing.T) {
		// the live :1 layout: five groups of two levels
		w := &Window{minKeycode: 8, keysymsPer: 10, keymap: []xproto.Keysym{
			'a', 'A', 'b', 'B', 'c', 'C', 'd', 'D', 'e', 'E',
		}}
		const group = 1 << 13
		require.Equal(t, xproto.Keysym('a'), w.keysymFor(8, 0))
		require.Equal(t, xproto.Keysym('A'), w.keysymFor(8, xproto.KeyButMaskShift))
		require.Equal(t, xproto.Keysym('b'), w.keysymFor(8, group))
		require.Equal(t, xproto.Keysym('B'), w.keysymFor(8, group|xproto.KeyButMaskShift))
	})

	t.Run("KeysymForGroupOutOfRange", func(t *testing.T) {
		// per=8 with group 3 inferred stride 4 reaches per: must not panic
		w := &Window{minKeycode: 248, keysymsPer: 8, keymap: make([]xproto.Keysym, 8*8)}
		w.keymap[0] = 'a'
		const group3 = 3 << 13
		require.NotPanics(t, func() { _ = w.keysymFor(255, group3) })
	})

	t.Run("KeysymForAltGrOnTwoLevelGroups", func(t *testing.T) {
		// per=10 is five groups of two levels: Mod5 must not reach a third level
		w := &Window{minKeycode: 8, keysymsPer: 10, keymap: []xproto.Keysym{
			'q', 'Q', 'w', 'W', 'e', 'E', 'r', 'R', 't', 'T',
		}}
		require.Equal(t, xproto.Keysym('q'), w.keysymFor(8, xproto.KeyButMaskMod5))
		require.Equal(t, xproto.Keysym('Q'),
			w.keysymFor(8, xproto.KeyButMaskShift|xproto.KeyButMaskMod5))
		const group1 = 1 << 13
		require.Equal(t, xproto.Keysym('w'), w.keysymFor(8, group1|xproto.KeyButMaskMod5))
	})
}

func TestWindow_PeekEvent(t *testing.T) {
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

func TestXkbDetectableAutoRepeatRequest(t *testing.T) {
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

func TestSupported(t *testing.T) {
	t.Run("X11SupportedNoDisplay", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		require.False(t, Supported())
	})

	t.Run("X11SupportedLive", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" {
			t.Skip("no DISPLAY")
		}
		require.True(t, Supported())
	})
}

func TestNewWindow(t *testing.T) {
	t.Run("X11WindowLive", func(t *testing.T) {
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
	})

	t.Run("TwoWindowRendersLive", func(t *testing.T) {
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
	})

	t.Run("NewWindowReturnsConnectError", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		_, err := NewWindow("no display", kit.NewContext(column.New(column.Opt{})), 32, 32)
		require.Error(t, err)
		require.Contains(t, err.Error(), "x11:")
	})
}

func TestParseXftDPI(t *testing.T) {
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

func TestDisplayScale(t *testing.T) {
	t.Setenv("BUI_UI_SCALE", "1.5")
	require.Equal(t, float32(1.5), displayScale(nil, nil))
	t.Setenv("BUI_UI_SCALE", "bad")
	require.Equal(t, float32(1), displayScale(nil, nil))
	t.Setenv("BUI_UI_SCALE", "")
	require.Equal(t, float32(1), displayScale(nil, nil))
}

func TestFindARGBVisual(t *testing.T) {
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

func TestKeepAlive(t *testing.T) {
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

func TestWindow_Run(t *testing.T) {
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

func saveHost(t testing.TB) {
	t.Helper()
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

func TestWindow_ClipGet(t *testing.T) {
	t.Run("X11IncrementalLive", func(t *testing.T) {
		owner := newCursorWindow(t)
		defer owner.ctx.Free()
		defer owner.Free()
		reader := newCursorWindow(t)
		defer reader.ctx.Free()
		defer reader.Free()

		want := strings.Repeat("界", 400000)
		owner.ClipSet(want)
		owner.sync()
		got, ok := reader.ClipGet()
		require.True(t, ok)
		require.Equal(t, len(want), len(got))
		require.Equal(t, want, got)
	})

	t.Run("X11ClipboardExternalLive", func(t *testing.T) {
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
		// Reclaim the selection and retry if another client takes it during the 300 ms wait.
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

		defer hostutil.SetClipboardBudget(hostutil.ClipboardBudget())
		hostutil.SetClipboardBudget(3)
		text, ok := win.ClipGet()
		require.False(t, ok)
		require.Empty(t, text)
		hostutil.SetClipboardBudget(0)
		ctx.ClipboardSet("owned text")
		require.Equal(t, "owned text", ctx.ClipboardGet())
	})

	t.Run("X11ClipboardNoneLive", func(t *testing.T) {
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
		require.Less(t, time.Since(start), hostutil.ClipboardTimeout())
	})
}

func TestWindow_RenderIfPending(t *testing.T) {
	w := &Window{renderPending: true, full: true, frameDue: time.Now().Add(time.Minute)}
	w.renderIfPending()
	require.True(t, w.renderPending, "a frame before its due time stays pending")

	w.mu.Lock()
	w.frameDue = time.Now().Add(-time.Millisecond)
	w.mu.Unlock()
	w.renderIfPending()
	require.False(t, w.renderPending, "a due frame renders (xid 0 returns early)")
}

func TestWindow_SetVSync(t *testing.T) {
	w := &Window{ctx: kit.NewContext(column.New(column.Opt{}))}
	defer w.ctx.Free()
	start := time.Now()
	require.True(t, w.VSync())
	w.finishFrame(start, true, true, true)
	require.True(t, w.frameDue.After(start))
	require.True(t, w.SetVSync(false))
	require.False(t, w.VSync())
	require.Zero(t, w.frameDue)
	w.RequestFrame(true)
	w.renderPending = false
	w.finishFrame(start, true, true, true)
	require.Zero(t, w.frameDue)
	require.False(t, w.renderPending)
	w.SetCallbacks(kit.WindowCallbacks{OnFrame: func(any, kit.HostWindow) {}})
	require.True(t, w.renderPending)
	require.True(t, w.SetVSync(true))
	w.finishFrame(start, true, true, true)
	require.True(t, w.frameDue.After(start))
}

func TestWindow_RequestFrame(t *testing.T) {
	due := time.Now().Add(time.Second)
	w := &Window{frameDue: due}
	w.RequestFrame(true)
	require.Equal(t, due, w.frameDue, "the C leaves frame_due to the render")
	require.True(t, w.wantFrame)
	require.True(t, w.renderPending)
	w.RequestFrame(false)
	require.Zero(t, w.frameDue)
}

func TestWindow_PutImage(t *testing.T) {
	w := newCursorWindow(t)
	defer w.ctx.Free()
	defer w.Free()
	w.Show()
	waitViewable(t, w)
	setup := *w.setup
	setup.MaximumRequestLength = 6 + 7
	w.setup = &setup
	require.Equal(t, 28, w.requestBytes())

	pixels := make([]uint32, 16*8)
	for i := range pixels {
		pixels[i] = uint32(i + 1)
	}
	w.putImage(pixels, 16, 8, w.xid, w.gc, 24, [4]int{2, 1, 13, 6})
	reply, err := xproto.GetImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(w.xid),
		2, 1, 13, 6, 0xffffff).Reply()
	require.NoError(t, err)
	require.Len(t, reply.Data, 13*6*4)

	for i := range 13 * 6 {
		require.Equal(t, pixels[(1+i/13)*16+2+i%13], binary.LittleEndian.Uint32(reply.Data[i*4:])&0xffffff)
	}
}

func TestWindow_Render(t *testing.T) {
	w := &Window{wantFrame: true}
	w.render(true) // xid 0 returns before drawing
	require.True(t, w.wantFrame, "without on_frame the request stays, as the C")
}

func TestWindow_Data(t *testing.T) {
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

func TestWindow_Pump(t *testing.T) {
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

func TestWindow_RenderNow(t *testing.T) {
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

func TestWindow_Touch(t *testing.T) {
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
	require.Equal(t, 0, w.Touch(1, kit.TouchDown, 20, 20, time.Second, 0))
	require.Equal(t, 1, w.Touch(1, kit.TouchUp, 20, 20, 1010*time.Millisecond, 0))
	require.Equal(t, 1, pressed)
	require.Equal(t, 0, (&Window{}).Touch(1, kit.TouchDown, 0, 0, 0, 0))
}

func TestWindow_IsOpen(t *testing.T) {
	var win kit.HostWindow = &Window{}
	require.NotNil(t, win)
	require.False(t, win.IsOpen())
	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestWindow_SetProgress(t *testing.T) {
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

func TestWindow_Dispatch(t *testing.T) {
	w := &Window{ownsClip: true}
	w.atoms.clipboard = 7
	w.dispatch(xproto.SelectionClearEvent{Selection: 8})
	require.True(t, w.ownsClip)
	w.dispatch(xproto.SelectionClearEvent{Selection: 7})
	require.False(t, w.ownsClip)
}

func TestWindow_SetCursor(t *testing.T) {
	t.Run("SetCursorAfterFreeDoesNotPanic", func(t *testing.T) {
		win := newCursorWindow(t)
		win.Free()
		require.NotPanics(t, func() {
			win.mu.Lock()
			win.xid = 1 // a SetCursor that passed the open check before Free ran
			win.mu.Unlock()
			win.applyCursor(kit.CursorProgress)
		})
		require.Empty(t, win.cursors)
		require.Zero(t, win.cursorFont)
	})

	t.Run("SetCursorConcurrentWithFree", func(t *testing.T) {
		win := newCursorWindow(t)

		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for i := range 50 {
					win.SetCursor(i % (kit.CursorProgress + 1))
				}
			})
		}
		win.Free()
		wg.Wait()
	})
}

func TestWindow_GPU(t *testing.T) {
	t.Run("GPUAutoUsesSoftwareWithoutDisplay", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "")
		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		w.syncGPU()

		require.Nil(t, w.glBack)
		require.Nil(t, w.vkBack)
		require.False(t, w.GPU())
		require.NoError(t, w.GPUErr())
		require.False(t, w.gpuWanted, "no GPU is selected")
		require.False(t, r.SinkAttached(), "the raster keeps drawing pixels")
	})

	t.Run("GPUUnavailableFallsBackToSoftware", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "gl")
		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.ErrorIs(t, w.gpuSetup(), selection.ErrRendererUnavailable)
		require.Nil(t, w.glBack)
		require.False(t, r.SinkAttached())

		// the loop records the failure and stops asking for GL
		w.syncGPU()
		require.Error(t, w.GPUErr())
		require.False(t, w.gpuWanted)
		require.False(t, w.GPU())
		require.False(t, r.SinkAttached())
	})
}

func TestWindow_SetRenderer(t *testing.T) {
	t.Setenv("DISPLAY", "")
	w := &Window{}
	require.ErrorIs(t, w.SetRenderer("webgl"), selection.ErrRendererUnsupported)
	require.ErrorIs(t, w.SetRenderer("vulkan"), selection.ErrRendererUnavailable)
	require.NoError(t, w.SetRenderer("software"))
	require.False(t, w.gpuWanted)
	require.True(t, w.gpuForced)
	require.Equal(t, selection.Software, w.RendererName())
}

func TestWindow_SetGPU(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv(gpuEnv, "")
	w := &Window{gpuWanted: true, gpuAPI: selection.Auto}
	w.SetGPU(false)
	require.False(t, w.gpuWanted)
	require.Equal(t, selection.Software, w.gpuAPI)
	require.Equal(t, selection.Software, w.RendererName())
}
