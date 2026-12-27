//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// X11 host mapping tests; live ones need DISPLAY.

package x11

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/internal/livelock"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/shell"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestWindow_InstallHost(t *testing.T) {
	ctx := rasm.NewContext(rasm.Init(&column.Column{}))

	ctx.Host = rasm.HostFuncs{DataFunc: func() any { return "before" }}

	w := &Window{ctx: ctx}
	w.installHost()
	require.Equal(t, "before", w.prevHost.Data(), "Free restores this host")
	require.Same(t, w, ctx.Host.Data())
}

func TestModsOf(t *testing.T) {
	cases := []struct {
		state uint16
		want  int
	}{
		{0, 0},
		{xproto.KeyButMaskShift, input.Shift},
		{xproto.KeyButMaskControl, input.Ctrl},
		{xproto.KeyButMaskMod1, input.Alt},
		{xproto.KeyButMaskButton1, input.Button1},
		{
			xproto.KeyButMaskShift | xproto.KeyButMaskControl |
				xproto.KeyButMaskMod1 | xproto.KeyButMaskButton1,
			input.Shift | input.Ctrl | input.Alt | input.Button1,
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
			"a one-level key ignores input.Shift")
		require.Equal(t, xproto.Keysym(0xff53), w.keysymFor(9, 0))

		w = &Window{keysymsPer: 2, minKeycode: 8, keymap: []xproto.Keysym{
			0, 0,
			0xff9d, 0xffb1, // KP_End / KP_1
		}}
		require.Equal(t, xproto.Keysym(0xffb1), w.keysymFor(9, xproto.KeyButMaskMod2),
			"NumLock selects the keypad level")
		require.Equal(t, xproto.Keysym(0xff9d), w.keysymFor(9, 0))
		require.Equal(t, xproto.Keysym(0xff9d), w.keysymFor(9, xproto.KeyButMaskShift),
			"input.Shift is ignored on the keypad")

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
	kp, ok = next.(xproto.KeyPressEvent)
	require.True(t, ok)
	require.NotEqual(t, release.Detail, kp.Detail)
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

	if !coretest.Live {
		return
	}

	t.Run("X11SupportedLive", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" {
			t.Fatal("no DISPLAY")
		}

		require.True(t, Supported())
	})
}

func TestNewWindow(t *testing.T) {
	if coretest.Live {
		t.Run("X11WindowLive", func(t *testing.T) {
			if os.Getenv("DISPLAY") == "" || !Supported() {
				t.Fatal("no X11 display")
			}

			t.Setenv("RASM_UI_SCALE", "1")

			root := rasm.Init(&column.Column{}).BaseWidget()
			ctx := rasm.NewContext(root)
			win, err := NewWindow("Rasm test", ctx, 64, 64)
			require.NoError(t, err)
			require.NotNil(t, win)

			defer win.Free()

			require.NoError(t, win.RenderNow())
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
			require.NoError(t, win.RunFor(10*time.Millisecond))
			require.NoError(t, win.RunFor(10*time.Millisecond))
			require.True(t, win.IsOpen())

			require.False(t, win.GPU())
			require.NoError(t, win.SetGPU(true))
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
				t.Fatal("no X11 display")
			}

			t.Setenv("RASM_UI_SCALE", "1")

			mk := func(title string) *Window {
				root := rasm.Init(&column.Column{}).BaseWidget()
				root.Add(rasm.Init(&button.Button{Caption: text.Text{Text: title}}))

				w, err := NewWindow(title, rasm.NewContext(root), 48, 48)
				require.NoError(t, err)
				require.NotNil(t, w)
				w.Show()

				return w
			}
			a, b := mk("race a"), mk("race b")

			defer a.Free()
			defer b.Free()

			done := make(chan error, 2)

			go func() {
				done <- a.RunFor(50 * time.Millisecond)
			}()
			go func() {
				done <- b.RunFor(50 * time.Millisecond)
			}()

			first, second := <-done, <-done
			require.NoError(t, first)
			require.NoError(t, second)
		})
	}

	t.Run("NewWindowReturnsConnectError", func(t *testing.T) {
		t.Setenv("DISPLAY", "")

		_, err := NewWindow("no display", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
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
	t.Setenv("RASM_UI_SCALE", "1.5")
	require.InDelta(t, 1.5, displayScale(nil, nil), 0)
	t.Setenv("RASM_UI_SCALE", "bad")
	require.InDelta(t, 1, displayScale(nil, nil), 0)
	t.Setenv("RASM_UI_SCALE", "")
	require.InDelta(t, 1, displayScale(nil, nil), 0)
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

func TestRuntime_KeepAlive(t *testing.T) {
	var r, other Runtime

	calls := 0

	require.True(t, r.WakeInit(func() { calls++ }))
	r.SetKeepAlive(true)
	require.True(t, r.KeepAlive())
	require.False(t, other.KeepAlive())
	r.SetStopCheck(func() bool { return true })
	require.NotNil(t, r.StopCheck())
	require.Nil(t, other.StopCheck())

	r.Wake()
	r.Wake()
	other.drainWake()
	require.Zero(t, calls)
	r.drainWake()
	require.Equal(t, 1, calls)
	r.drainWake()
	require.Equal(t, 1, calls)
}

func TestWindow_Run(t *testing.T) {
	var r Runtime

	fired := 0
	w := &Window{
		runtime: &r,
		xid:     1,
		events:  make(chan xgb.Event),
		wake:    make(chan struct{}, 1),
		timers: map[int64]*windowTimer{
			1: {id: 1, due: time.Now().Add(-time.Second), user: true},
		},
		cb: rasm.WindowCallbacks{OnTimer: func(any, rasm.HostWindow, int) { fired++ }},
	}

	r.SetKeepAlive(true)
	r.SetStopCheck(func() bool { return true })

	done := make(chan error, 1)

	go func() {
		done <- w.Run()
	}()

	r.Wake() // a turn, then the stop check

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("keep-alive Run did not stop")
	}

	require.Equal(t, 1, fired)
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

func TestWindow_RenderIfPending(t *testing.T) {
	w := &Window{renderPending: true, full: true, frameDue: time.Now().Add(time.Minute)}
	require.NoError(t, w.renderIfPending())
	require.True(t, w.renderPending, "a frame before its due time stays pending")

	w.mu.Lock()

	w.frameDue = time.Now().Add(-time.Millisecond)
	w.mu.Unlock()
	require.NoError(t, w.renderIfPending())
	require.False(t, w.renderPending, "a due frame renders (xid 0 returns early)")
}

func TestWindow_SetVSync(t *testing.T) {
	w := &Window{ctx: rasm.NewContext(rasm.Init(&column.Column{}))}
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
	w.SetCallbacks(rasm.WindowCallbacks{OnFrame: func(any, rasm.HostWindow) {}})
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

type testBackend func()

func (testBackend) Sink() gpu.Sink {
	return &gpu.FuncSink{}
}

func (testBackend) Present() error {
	return nil
}

func (testBackend) SetVSync(bool) bool {
	return true
}

func (closeDevice testBackend) Close() {
	closeDevice()
}

func TestWindow_Render(t *testing.T) {
	w := &Window{wantFrame: true}
	require.NoError(t, w.render(true, false))
	require.True(t, w.wantFrame, "without on_frame the request stays, as the C")

	t.Run("CleanupClosesWindow", func(t *testing.T) {
		win := &Window{xid: 1, gpuXid: 1, gpuWanted: true, gpuDirty: true}

		win.backend = testBackend(func() { win.closeWindow(1) })
		win.SetCallbacks(rasm.WindowCallbacks{OnFrame: func(any, rasm.HostWindow) {
			t.Fatal("frame callback after device cleanup closed the window")
		}})
		win.RequestFrame(true)
		require.NoError(t, win.RenderNow())
		require.False(t, win.IsOpen())
	})

	for _, mode := range []string{"manual", "loop"} {
		t.Run(mode+" submission failure", func(t *testing.T) {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))
			defer ctx.Free()

			var reported []error

			ctx.OnRenderError = func(err error) { reported = append(reported, err) }

			failure := errors.New("submission failed")
			r := gpu.NewRaster(16, 16)
			r.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})

			win := &Window{
				ctx: ctx, xid: 1, w: 16, h: 16, raster: r, renderPending: true,
				gpuWanted: true, gpuXid: 1, backend: testBackend(func() {}),
			}
			if mode == "manual" {
				require.ErrorIs(t, win.RenderNow(), failure)
				require.Empty(t, reported)
			} else {
				require.NoError(t, win.renderIfPending())
				require.Len(t, reported, 1)
				require.ErrorIs(t, reported[0], failure)
			}

			require.False(t, win.GPU())
			require.False(t, r.SinkAttached())
			require.True(t, win.renderPending)
			require.True(t, win.full)
			require.Zero(t, win.Frames())
		})
	}
}

type touchbot struct {
	rasm.Base
	pressed *int
}

func (*touchbot) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "touchbot", Flags: rasm.ClsInteractive}
}

func (c *touchbot) Press(*input.Event) int {
	*c.pressed++

	return 1
}

func TestWindow_Touch(t *testing.T) {
	pressed := 0
	widget := &touchbot{pressed: &pressed}
	root := rasm.Init(&column.Column{}).BaseWidget()
	n := rasm.InitBase(widget)
	root.Add(n)

	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 300, 200
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n.X, n.Y, n.W, n.H = 0, 0, 300, 200

	w := &Window{ctx: ctx}
	require.Equal(t, 0, w.Touch(1, input.TouchDown, 20, 20, time.Second, 0))
	require.Equal(t, 1, w.Touch(1, input.TouchUp, 20, 20, 1010*time.Millisecond, 0))
	require.Equal(t, 1, pressed)
	require.Equal(t, 0, (&Window{}).Touch(1, input.TouchDown, 0, 0, 0, 0))
}

func TestWindow_IsOpen(t *testing.T) {
	var win rasm.HostWindow = &Window{}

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
	_ = os.Setenv("RASM_GPU", "software")

	release := livelock.Acquire()
	code := m.Run()

	release()
	os.Exit(code)
}

func TestWindow_Dispatch(t *testing.T) {
	t.Run("ServerDestroyedWindow", func(t *testing.T) {
		closed := 0
		ctx := &rasm.Context{OnHostClosed: func() { closed++ }}
		w := &Window{xid: 2, ctx: ctx}

		w.dispatch(xproto.DestroyNotifyEvent{Window: 1})
		require.True(t, w.IsOpen(), "a replaced X window can still send events")
		require.Zero(t, closed)

		w.dispatch(xproto.DestroyNotifyEvent{Window: 2})
		require.False(t, w.IsOpen())
		require.Equal(t, 1, closed)
		w.Close()
		require.Equal(t, 1, closed)
	})

	w := &Window{ownsClip: true}

	w.atoms.clipboard = 7
	w.dispatch(xproto.SelectionClearEvent{Selection: 8})
	require.True(t, w.ownsClip)
	w.dispatch(xproto.SelectionClearEvent{Selection: 7})
	require.False(t, w.ownsClip)
}

func TestWindow_GPU(t *testing.T) {
	t.Run("GPUAutoUsesSoftwareWithoutDisplay", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(selection.RendererEnv, "")

		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.NoError(t, w.syncGPU())

		require.Nil(t, w.backend)
		require.False(t, w.GPU())
		require.False(t, w.gpuWanted, "no GPU is selected")
		require.False(t, r.SinkAttached(), "the raster keeps drawing pixels")
	})

	t.Run("GPUUnavailableFallsBackToSoftware", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(selection.RendererEnv, "gl")

		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.ErrorIs(t, w.gpuSetup(), selection.ErrRendererUnavailable)
		require.Nil(t, w.backend)
		require.False(t, r.SinkAttached())

		w.renderPending = true
		require.ErrorIs(t, w.RunFor(time.Second), selection.ErrRendererUnavailable)
		require.True(t, w.full)
		require.True(t, w.renderPending)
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
	t.Setenv(selection.RendererEnv, "")

	w := &Window{gpuWanted: true, gpuAPI: selection.Auto}
	require.NoError(t, w.SetGPU(false))
	require.False(t, w.gpuWanted)
	require.Equal(t, selection.Software, w.gpuAPI)
	require.Equal(t, selection.Software, w.RendererName())

	t.Setenv(selection.RendererEnv, "invalid")
	require.ErrorIs(t, w.SetGPU(true), selection.ErrUnknownRenderer)
	require.False(t, w.gpuWanted)
}
