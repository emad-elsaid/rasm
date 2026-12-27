//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/host/selection"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/internal/livelock"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/rajveermalviya/go-wayland/wayland/stable/viewporter"
	xdg_shell "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestSupported(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	require.False(t, Supported())
}

func TestRuntime_NewWindowWithRenderer(t *testing.T) {
	var r Runtime

	calls := 0

	r.SetKeepAlive(true)
	r.SetStopCheck(func() bool { return true })
	require.True(t, r.WakeInit(func() { calls++ }))

	t.Run("failed connection can be retried", func(t *testing.T) {
		t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
		t.Setenv("WAYLAND_DISPLAY", "missing")

		_, err := r.NewWindowWithRenderer("missing", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32, "")
		require.Error(t, err)
		require.Nil(t, r.host)
		require.True(t, r.KeepAlive())
		require.NotNil(t, r.StopCheck())
		require.True(t, r.StopCheck()())
	})

	if !coretest.Live {
		return
	}

	t.Run("WaylandRuntimeLive", func(t *testing.T) {
		liveHost(t)

		open := func(runtime *Runtime) *Window {
			ctx := rasm.NewContext(rasm.Init(&column.Column{}))
			t.Cleanup(ctx.Free)

			win, err := runtime.NewWindowWithRenderer("shared", ctx, 32, 32, selection.Software)
			require.NoError(t, err)
			t.Cleanup(win.Free)

			return win
		}

		a, b := open(&r), open(&r)
		other := open(new(Runtime))

		require.Same(t, a.host, b.host)
		require.NotSame(t, a.host, other.host)
		require.Equal(t, 2, a.Pump())
		require.Equal(t, 1, other.Pump())
		a.Free()
		require.Equal(t, 1, b.Pump())
		b.Free()
		require.Nil(t, r.host)

		select {
		case <-b.host.readerDone:
		default:
			t.Fatal("reader still running after Free")
		}

		next := open(&r)
		require.NotSame(t, a.host, next.host)
		require.True(t, r.KeepAlive())
		require.NotNil(t, r.StopCheck())
		require.Zero(t, calls)
		r.Wake()
		require.Equal(t, 1, next.Pump())
		require.Equal(t, 1, calls)
		require.Equal(t, 1, other.Pump())
	})
}

func TestRuntime_Wake(t *testing.T) {
	var r Runtime

	h := r.state()
	win := &Window{host: h}
	calls := 0

	r.SetKeepAlive(true)
	r.SetStopCheck(func() bool { return calls == 2 })
	require.True(t, r.WakeInit(func() {
		calls++
		if calls == 1 {
			r.Wake()
		}
	}))

	h.signal()
	require.NoError(t, h.turn(true))
	require.Zero(t, calls)

	done := make(chan struct{})

	go func() {
		r.Wake()
		r.Wake()
		close(done)
	}()

	<-done

	require.Zero(t, calls)
	require.NoError(t, h.turn(true))
	require.Equal(t, 1, calls)
	require.NoError(t, win.RunFor(time.Second))
	require.Equal(t, 2, calls)
	require.NoError(t, h.turn(true))
	require.Equal(t, 2, calls)
}

func TestNewWindow(t *testing.T) {
	t.Run("NewWindowNoDisplay", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "")

		_, err := NewWindow("no display", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
		require.Error(t, err)
		require.Contains(t, err.Error(), "wayland:")
	})

	if !coretest.Live {
		return
	}

	t.Run("WaylandWindowLive", func(t *testing.T) {
		liveHost(t)
		t.Setenv("RASM_UI_SCALE", "1")

		root := rasm.Init(&column.Column{}).BaseWidget()
		ctx := rasm.NewContext(root)
		win, err := NewWindow("Rasm wayland test", ctx, 64, 64)
		require.NoError(t, err)
		require.NotNil(t, win)

		defer win.Free()

		w, h := win.GetSize()
		require.Equal(t, 64, w)
		require.Equal(t, 64, h)
		require.NotZero(t, win.Handle())
		require.True(t, win.IsOpen())

		win.Show()
		require.NoError(t, win.RenderNow())
		require.Equal(t, 1, win.Frames())

		win.SetSize(80, 70)

		w, h = win.GetSize()
		require.Equal(t, 80, w)
		require.Equal(t, 70, h)
		require.NoError(t, win.RenderNow())
		waitFrames(t, win, 2)

		require.False(t, win.GPU())
		require.NoError(t, win.SetGPU(true))
		require.False(t, win.GPU())

		ctx.Clipboard.Set("wayland host text")
		require.Equal(t, "wayland host text", ctx.Clipboard.Get())

		win.SetTitle("Rasm wayland renamed")
		win.WM("minsize", 40, 30)
		win.WM("maxsize", 400, 300)
		win.WM("state", 0, 0)
		require.True(t, win.IsOpen())

		win.Quit()
		require.NoError(t, win.RunFor(20*time.Millisecond))
		require.True(t, win.IsOpen())

		win.Close()
		require.False(t, win.IsOpen())

		w, h = win.GetSize()
		require.Zero(t, w)
		require.Zero(t, h)
	})
}

func TestWindow_IsOpen(t *testing.T) {
	var win rasm.HostWindow = &Window{}

	require.NotNil(t, win)
	require.False(t, win.IsOpen())

	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func pixels(data []byte) []uint32 {
	out := make([]uint32, len(data)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(data[i*4:])
	}

	return out
}

func TestWindow_ConfigureSize(t *testing.T) {
	t.Run("ConfigureSize", func(t *testing.T) {
		t.Run("integer scale", func(t *testing.T) {
			win := &Window{lw: 10, lh: 10, w: 20, h: 20, bscale: 2, rscale: 2}
			win.configureSize(30, 40)
			require.Equal(t, 30, win.lw)
			require.Equal(t, 40, win.lh)
			require.Equal(t, 60, win.w)
			require.Equal(t, 80, win.h)
			require.True(t, win.renderPending)
		})
		t.Run("fractional scale", func(t *testing.T) {
			win := &Window{lw: 10, lh: 10, w: 15, h: 15, bscale: 1, rscale: 1.5, fracUsed: true}
			win.configureSize(20, 30)
			require.Equal(t, 30, win.w)
			require.Equal(t, 45, win.h)
		})
		t.Run("zero keeps the client size", func(t *testing.T) {
			win := &Window{lw: 10, lh: 10, w: 10, h: 10, bscale: 1, rscale: 1}
			win.configureSize(0, 0)
			require.Equal(t, 10, win.lw)
			require.False(t, win.renderPending)
		})
	})

	t.Run("ConfigureSizeReappliesViewport", func(t *testing.T) {
		win := &Window{fracUsed: true, lw: 30, lh: 40, w: 30, h: 40, rscale: 1}
		peer := surfacePeer(t, win)
		win.configureSize(30, 40)
		checkDestination(t, peer, win, 30, 40)
	})
}

func TestHostState_ToplevelConfigure(t *testing.T) {
	win := &Window{host: &hostState{syncMode: true}, bscale: 1, rscale: 1, lw: 1, lh: 1, w: 1, h: 1}
	states := make([]byte, 8)
	binary.LittleEndian.PutUint32(states[0:], uint32(xdg_shell.ToplevelStateMaximized))
	win.host.toplevelConfigure(win, xdg_shell.ToplevelConfigureEvent{Width: 40, Height: 30, States: states})
	require.True(t, win.maximized)
	require.Equal(t, 40, win.lw)
	require.Equal(t, 30, win.lh)
	win.host.toplevelConfigure(win, xdg_shell.ToplevelConfigureEvent{Width: 40, Height: 30})
	require.False(t, win.maximized)
}

func TestWindow_ApplyViewport(t *testing.T) {
	t.Run("ViewportReappliedOnResize", func(t *testing.T) {
		win := &Window{
			host:     &hostState{},
			open:     true,
			fracUsed: true,
			lw:       10,
			lh:       10,
			w:        15,
			h:        15,
			uiScale:  1.5,
			rscale:   1.5,
		}
		peer := surfacePeer(t, win)
		win.applyViewport()
		checkDestination(t, peer, win, 10, 10)

		win.SetSize(30, 40)
		require.Equal(t, 30, win.lw)
		require.Equal(t, 40, win.lh)
		require.Equal(t, 45, win.w)
		require.Equal(t, 60, win.h)
		checkDestination(t, peer, win, 30, 40)

		win.fracUsed = false
		win.applyViewport()
		checkRequest(t, peer, win.viewport, 2, ^uint32(0), ^uint32(0))
	})

	if !coretest.Live {
		return
	}

	t.Run("WaylandResizeViewportLive", func(t *testing.T) {
		liveHost(t)
		t.Setenv("RASM_UI_SCALE", "1")

		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		win, err := NewWindow("viewport resize", ctx, 64, 64)
		require.NoError(t, err)

		defer win.Free()

		win.Show()
		require.NoError(t, win.RenderNow())

		win.SetSize(120, 90)
		win.mu.Lock()

		lw, lh, frac := win.lw, win.lh, win.fracUsed
		win.mu.Unlock()
		require.Equal(t, 120, lw)
		require.Equal(t, 90, lh)

		if frac {
			require.NotNil(t, win.viewport)
		}

		require.NoError(t, win.RenderNow())
		waitFrames(t, win, 2)
		require.Equal(t, 120, win.raster.Width())
		require.Equal(t, 90, win.raster.Height())
	})
}

func TestWindow_ApplyScale(t *testing.T) {
	t.Run("redraw can lock the window", func(t *testing.T) {
		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		defer ctx.Free()

		win := &Window{ctx: ctx, open: true, lw: 10, lh: 10}
		ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
			require.True(t, win.mu.TryLock(), "scale change requested redraw under the window lock")
			win.mu.Unlock()
		}})
		win.applyScale(2)
		win.applyFractional(1.25)
	})

	t.Run("ApplyScale", func(t *testing.T) {
		t.Setenv("RASM_UI_SCALE", "1.5")

		win := &Window{lw: 10, lh: 10, open: true}
		win.applyScale(2)
		require.Equal(t, 2, win.bscale)
		require.InDelta(t, 1.5, win.uiScale, 0)
		require.Equal(t, 20, win.w, "lw * bscale, the C's raster size")
		require.Equal(t, 20, win.h)
		require.True(t, win.renderPending)

		win.applyFractional(1.25)
		require.True(t, win.fracUsed)
		require.Equal(t, 13, win.w)
		require.Equal(t, 13, win.h)
	})

	t.Run("ApplyScaleDesignSize", func(t *testing.T) {
		t.Run("integer", func(t *testing.T) {
			t.Setenv("RASM_UI_SCALE", "")

			win := &Window{designW: 64, designH: 48, lw: 64, lh: 48, open: true}
			win.applyScale(2)
			require.Equal(t, 64, win.lw, "a 64 design-px window is 64 logical units at scale 2")
			require.Equal(t, 128, win.w)
			require.Equal(t, 96, win.h)
		})
		t.Run("fractional with UI scale", func(t *testing.T) {
			t.Setenv("RASM_UI_SCALE", "1")

			win := &Window{designW: 64, designH: 64, lw: 64, lh: 64, open: true}
			win.applyFractional(1.25)
			require.Equal(t, 51, win.lw, "64 design px at UI scale 1 over 1.25 = 51.2")
			require.Equal(t, 64, win.w)
			require.Equal(t, 64, win.h)
		})
	})
}

// liveHost requires a working Wayland compositor.
func liveHost(tb testing.TB) {
	tb.Helper()

	if os.Getenv("WAYLAND_DISPLAY") == "" {
		tb.Fatal("no Wayland display")
	}

	require.True(tb, Supported(), "the compositor must accept a toplevel")
}

// liveWait is generous: the compositor can stall while other packages render.
const liveWait = 10 * time.Second

func waitFrames(t *testing.T, win *Window, n int) {
	t.Helper()

	deadline := time.Now().Add(liveWait)
	for win.Frames() < n {
		if time.Now().After(deadline) {
			t.Fatalf("frame %d never presented (frames=%d)", n, win.Frames())
		}

		win.Pump()
		time.Sleep(2 * time.Millisecond)
	}
}

func TestSafeDispatch(t *testing.T) {
	h := &hostState{syncMode: true, offers: map[uint32]*client.DataOffer{}, offerMimes: map[uint32][]string{}}

	proxies := map[string]client.Dispatcher{
		"pointer":    &pointerProxy{h: h},
		"keyboard":   &keyboardProxy{h: h},
		"touch":      &touchProxy{h: h},
		"textinput":  &textInputProxy{h: h},
		"datadevice": &dataDevice{h: h},
		"layer":      &layerSurface{h: h},
		"primarydev": &primaryDevice{h: h},
		"primaryoff": &primaryOffer{h: h},
	}
	for name, p := range proxies {
		for opcode := range uint32(12) {
			for _, n := range []int{0, 1, 3, 7} {
				t.Run(name, func(t *testing.T) {
					require.NotPanics(t, func() { safeDispatch(p, opcode, -1, make([]byte, n)) })
				})
			}
		}
	}
}

func TestWindow_Close(t *testing.T) {
	var fds [2]int

	require.NoError(t, unix.Pipe2(fds[:], unix.O_CLOEXEC))

	defer func() { _ = unix.Close(fds[0]) }()

	h := &hostState{syncMode: true}
	safeDispatch(&keyboardProxy{h: h}, 0, fds[1], nil)

	_, err := unix.FcntlInt(uintptr(fds[1]), unix.F_GETFD, 0)
	require.Equal(t, unix.EBADF, err)
}

func TestHostState_ProcessQueue(t *testing.T) {
	h := &hostState{queue: make(chan queuedEvent, 2)}

	var order []int

	h.post(func() {
		h.post(func() { order = append(order, 2) })
		h.post(func() { order = append(order, 3) })
		h.post(func() { order = append(order, 4) })
	})
	h.post(func() { order = append(order, 1) })
	h.processQueue()
	require.Equal(t, []int{1, 2, 3, 4}, order)
}

func displayPeer(t *testing.T) (*client.Display, net.Conn) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "wl")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	require.NoError(t, err)

	defer func() { _ = listener.Close() }()

	display, err := client.Connect(path)
	require.NoError(t, err)

	peer, err := listener.Accept()
	require.NoError(t, err)

	t.Cleanup(func() { _ = peer.Close() })

	return display, peer
}

func surfacePeer(t *testing.T, win *Window) net.Conn {
	t.Helper()

	display, peer := displayPeer(t)
	ctx := display.Context()

	t.Cleanup(func() { _ = ctx.Close() })

	win.surface = client.NewSurface(ctx)
	win.viewport = viewporter.NewViewport(ctx)

	return peer
}

func checkRequest(t *testing.T, peer net.Conn, proxy client.Proxy, opcode uint32, args ...uint32) {
	t.Helper()

	got := make([]uint32, 2+len(args))

	require.NoError(t, peer.SetReadDeadline(time.Now().Add(time.Second)))
	require.NoError(t, binary.Read(peer, binary.NativeEndian, got))
	require.Equal(t, proxy.ID(), got[0])
	require.Equal(t, opcode, got[1]&0xffff)
	require.Equal(t, 4*len(got), int(got[1]>>16))
	require.Equal(t, append([]uint32{}, args...), got[2:])
}

func checkDestination(t *testing.T, peer net.Conn, win *Window, width, height uint32) {
	t.Helper()
	checkRequest(t, peer, win.surface, 8, 1)
	checkRequest(t, peer, win.viewport, 2, width, height)
}

func TestHostState_Commit(t *testing.T) {
	win := &Window{host: &hostState{}, unpaced: true, bscale: 2, raster: gpu.NewRaster(2, 2)}
	peer := surfacePeer(t, win)
	checkFrame := func(buffer *client.Buffer) {
		t.Helper()
		checkRequest(t, peer, win.surface, 9, 0, 0, 2, 2)
		checkRequest(t, peer, win.surface, 8, 2)
		checkRequest(t, peer, win.surface, 1, buffer.ID(), 0, 0)
		checkRequest(t, peer, win.surface, 6)
	}

	for i := range win.bufs {
		b := &win.bufs[i]

		b.buffer = client.NewBuffer(win.surface.Context())
		b.data = make([]byte, 16)
		require.NoError(t, win.host.present(win, b, true))
		checkFrame(b.buffer)
		require.True(t, b.busy)
	}

	win.backend = &dmaFake{}

	set := &dmabufSet{busy: make([]bool, 2), changed: rasm.Pixels(0, 0, 2, 2)}

	for i := range set.busy {
		set.bufs = append(set.bufs, client.NewBuffer(win.surface.Context()))
		require.NoError(t, win.host.presentDmabuf(win, set, i))
		require.Equal(t, i, set.last)
		checkFrame(set.bufs[set.last])
	}
}

func TestHostState_Disconnect(t *testing.T) {
	display, peer := displayPeer(t)

	var err error

	h := &hostState{display: display, queue: make(chan queuedEvent, 1), pendingFD: -1}

	var fds [3]int

	for i := range fds {
		fds[i], err = unix.MemfdCreate("wayland-test", unix.MFD_CLOEXEC)
		require.NoError(t, err)
	}

	h.setPendingFD(fds[0])

	for _, fd := range fds[1:] {
		h.postFD(fd, func() { t.Fatal("dispatched during shutdown") })
	}

	h.startReader()

	header := append(dmaU32(1), dmaU32(8<<16)...)

	_, err = peer.Write(append(header, header...))
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(h.queue) == 1 }, time.Second, time.Millisecond)
	h.disconnect()
	require.NoError(t, h.err())

	for _, fd := range fds {
		require.ErrorIs(t, unix.Fstat(fd, &unix.Stat_t{}), unix.EBADF)
	}
}

func TestHostState_BindOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wl-outputs")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	require.NoError(t, err)

	defer func() { _ = listener.Close() }()

	display, err := client.Connect(path)
	require.NoError(t, err)

	defer func() { _ = display.Context().Close() }()

	h := &hostState{display: display, syncMode: true}
	for i := range uint32(12) {
		h.bindOutput(i+1, i+1, func(client.Proxy, string, uint32) {})
	}

	require.Len(t, h.outputs, 12)

	for i, out := range h.outputs {
		out.output.Dispatch(3, -1, dmaU32(uint32(i+2)))
		require.Equal(t, i+2, out.scale)
	}

	for _, name := range []uint32{1, 12} {
		h.removeOutput(name)
	}

	require.Len(t, h.outputs, 10)
	require.Equal(t, uint32(2), h.outputs[0].name)
	require.Equal(t, uint32(11), h.outputs[9].name)
}

func TestHostState_WaitConfigure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)

	defer func() { _ = ln.Close() }()

	go func() {
		c, acceptErr := ln.Accept()
		if acceptErr == nil {
			defer func() { _ = c.Close() }()

			_, _ = io.Copy(io.Discard, c)
		}
	}()

	display, err := client.Connect(filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)

	h := &hostState{display: display, pendingFD: -1}
	win := &Window{host: h}
	done := make(chan struct{})

	go func() {
		h.waitConfigure(win, 100*time.Millisecond)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("waitConfigure never returned")
	}

	require.ErrorIs(t, h.err(), errConfigureTimeout)
}

// TestMain forces the software renderer so tests never touch a GPU.
func TestMain(m *testing.M) {
	_ = os.Setenv("RASM_GPU", "software")

	release := livelock.Acquire()
	code := m.Run()

	release()
	os.Exit(code)
}

func TestWindow_SetGPU(t *testing.T) {
	w := &Window{host: &hostState{}}

	t.Setenv(selection.RendererEnv, "gl")
	require.ErrorIs(t, w.SetGPU(true), selection.ErrRendererUnsupported)
	require.False(t, w.gpu)
	require.NoError(t, w.SetGPU(false))
}

func TestWindow_Run(t *testing.T) {
	h := new(Runtime).state()

	h.openCount = 1

	ctx := rasm.NewContext(rasm.Init(&column.Column{}))

	var reported []error

	ctx.OnRenderError = func(err error) { reported = append(reported, err) }

	w := &Window{
		host: h, ctx: ctx, open: true, configured: true, raster: gpu.NewRaster(4, 4),
		gpu: true, gpuForced: true, gpuAPI: "gl", renderPending: true,
	}

	h.windows = []*Window{w}
	require.ErrorIs(t, w.Run(), selection.ErrRendererUnsupported)
	require.Empty(t, reported)
	require.True(t, w.full && w.renderPending)

	w.gpu = true
	w.holdUntil = time.Time{}

	require.NoError(t, h.turn(true))
	require.Len(t, reported, 1)
	require.ErrorIs(t, reported[0], selection.ErrRendererUnsupported)
}

func TestWindow_SetRenderer(t *testing.T) {
	w := &Window{host: &hostState{}}
	require.ErrorIs(t, w.SetRenderer("gl"), selection.ErrRendererUnsupported)
	require.ErrorIs(t, w.SetRenderer("webgl"), selection.ErrRendererUnsupported)
	require.NoError(t, w.SetRenderer("software"))
	require.False(t, w.gpu)
	require.True(t, w.gpuForced)
	require.Equal(t, selection.Software, w.RendererName())
}
