//go:build linux && !js

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/host/selection"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/internal/livelock"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	xdg "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestSupported(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	require.False(t, Supported())
}

func TestNewWindow(t *testing.T) {
	t.Run("NewWindowNoDisplay", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "")
		_, err := NewWindow("no display", kit.NewContext(column.New(column.Opt{})), 32, 32)
		require.Error(t, err)
		require.Contains(t, err.Error(), "wayland:")
	})

	t.Run("WaylandWindowLive", func(t *testing.T) {
		liveHost(t)
		t.Setenv("BUI_UI_SCALE", "1")
		root := column.New(column.Opt{}).BaseWidget()
		ctx := kit.NewContext(root)
		win, err := NewWindow("bui-go wayland test", ctx, 64, 64)
		require.NoError(t, err)
		require.NotNil(t, win)
		defer win.Free()

		w, h := win.GetSize()
		require.Equal(t, 64, w)
		require.Equal(t, 64, h)
		require.NotZero(t, win.Handle())
		require.True(t, win.IsOpen())

		win.Show()
		win.RenderNow()
		require.Equal(t, 1, win.Frames())

		win.SetSize(80, 70)
		w, h = win.GetSize()
		require.Equal(t, 80, w)
		require.Equal(t, 70, h)
		win.RenderNow()
		waitFrames(t, win, 2)

		require.False(t, win.GPU())
		win.SetGPU(true)
		require.False(t, win.GPU())

		ctx.ClipboardSet("wayland host text")
		require.Equal(t, "wayland host text", ctx.ClipboardGet())

		win.SetTitle("bui-go wayland renamed")
		win.WM("minsize", 40, 30)
		win.WM("maxsize", 400, 300)
		win.WM("state", 0, 0)
		require.True(t, win.IsOpen())

		win.Quit()
		win.RunFor(20 * time.Millisecond)
		require.True(t, win.IsOpen())

		win.Close()
		require.False(t, win.IsOpen())
		w, h = win.GetSize()
		require.Zero(t, w)
		require.Zero(t, h)
	})
}

func TestWindow_IsOpen(t *testing.T) {
	var win kit.HostWindow = &Window{}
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
		win := &Window{fracUsed: true, lw: 30, lh: 40, w: 30, h: 40, rscale: 1, vpW: 1, vpH: 1}
		win.configureSize(30, 40)
		require.Equal(t, 30, win.vpW, "an unchanged configure must still re-apply the destination")
		require.Equal(t, 40, win.vpH)
	})
}

func TestHostState_ToplevelConfigure(t *testing.T) {
	win := &Window{host: &hostState{syncMode: true}, bscale: 1, rscale: 1, lw: 1, lh: 1, w: 1, h: 1}
	states := make([]byte, 8)
	binary.LittleEndian.PutUint32(states[0:], uint32(xdg.ToplevelStateMaximized))
	win.host.toplevelConfigure(win, xdg.ToplevelConfigureEvent{Width: 40, Height: 30, States: states})
	require.True(t, win.maximized)
	require.Equal(t, 40, win.lw)
	require.Equal(t, 30, win.lh)
	win.host.toplevelConfigure(win, xdg.ToplevelConfigureEvent{Width: 40, Height: 30})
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
			w:        10,
			h:        10,
			uiScale:  1,
			rscale:   1,
		}
		win.applyViewport()
		require.Equal(t, 10, win.vpW)
		require.Equal(t, 10, win.vpH)
		win.SetSize(30, 40)
		require.Equal(t, 30, win.lw)
		require.Equal(t, 40, win.lh)
		require.Equal(t, 30, win.vpW, "SetSize must re-apply the viewport destination")
		require.Equal(t, 40, win.vpH)
	})

	t.Run("WaylandResizeViewportLive", func(t *testing.T) {
		liveHost(t)
		t.Setenv("BUI_UI_SCALE", "1")
		ctx := kit.NewContext(column.New(column.Opt{}))
		win, err := NewWindow("viewport resize", ctx, 64, 64)
		require.NoError(t, err)
		defer win.Free()
		win.Show()
		win.RenderNow()

		win.SetSize(120, 90)
		win.mu.Lock()
		lw, lh, frac, vpw, vph := win.lw, win.lh, win.fracUsed, win.vpW, win.vpH
		win.mu.Unlock()
		require.Equal(t, 120, lw)
		require.Equal(t, 90, lh)
		if frac {
			require.Equal(t, 120, vpw, "SetSize re-applies the viewport destination")
			require.Equal(t, 90, vph)
		}
		win.RenderNow()
		waitFrames(t, win, 2)
	})
}

func TestWindow_ApplyScale(t *testing.T) {
	t.Run("ApplyScale", func(t *testing.T) {
		t.Setenv("BUI_UI_SCALE", "1.5")
		win := &Window{lw: 10, lh: 10, open: true}
		win.applyScale(2)
		require.Equal(t, 2, win.bscale)
		require.Equal(t, float32(1.5), win.uiScale)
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
			t.Setenv("BUI_UI_SCALE", "")
			win := &Window{designW: 64, designH: 48, lw: 64, lh: 48, open: true}
			win.applyScale(2)
			require.Equal(t, 64, win.lw, "a 64 design-px window is 64 logical units at scale 2")
			require.Equal(t, 128, win.w)
			require.Equal(t, 96, win.h)
		})
		t.Run("fractional with UI scale", func(t *testing.T) {
			t.Setenv("BUI_UI_SCALE", "1")
			win := &Window{designW: 64, designH: 64, lw: 64, lh: 64, open: true}
			win.applyFractional(1.25)
			require.Equal(t, 51, win.lw, "64 design px at UI scale 1 over 1.25 = 51.2")
			require.Equal(t, 64, win.w)
			require.Equal(t, 64, win.h)
		})
	})
}

// liveHost skips unless a Wayland session is present.
func liveHost(t testing.TB) {
	t.Helper()
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no Wayland display")
	}
	require.True(t, Supported(), "the compositor must accept a toplevel")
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

func waitBufFree(t *testing.T, win *Window, i int) {
	t.Helper()

	deadline := time.Now().Add(liveWait)
	for win.bufs[i].busy {
		if time.Now().After(deadline) {
			t.Fatalf("buffer %d never released", i)
		}
		// Pump would let a configure redraw reclaim the buffer before the test sees its release.
		win.host.turnMu.Lock()
		win.host.processQueue()
		win.host.turnMu.Unlock()
		time.Sleep(2 * time.Millisecond)
	}
}

func checkPresented(t *testing.T, win *Window) {
	t.Helper()
	win.mu.Lock()
	idx := win.lastBuf
	win.mu.Unlock()
	require.True(t, bytes.Equal(win.bufs[idx].data, rasterBytes(win.raster)),
		"presented buffer %d differs from the raster", idx)
}

func rasterBytes(r *gpu.Raster) []byte {
	px := r.Pixels()

	out := make([]byte, len(px)*4)
	for i, v := range px {
		binary.LittleEndian.PutUint32(out[i*4:], v)
	}

	return out
}

func TestWindow_SetVSync(t *testing.T) {
	liveHost(t)
	win, err := NewWindow("frame pacing", kit.NewContext(column.New(column.Opt{})), 64, 64)
	require.NoError(t, err)
	defer win.Free()
	require.True(t, win.VSync())
	require.True(t, win.SetVSync(false))
	win.Show()
	win.RenderNow()
	require.Equal(t, 1, win.Frames())
	require.Nil(t, win.frameCB)
	require.True(t, win.SetVSync(true))
	win.RequestFrame(true)
	win.RenderNow()
	require.False(t, win.renderPending)
	require.NotNil(t, win.frameCB)
	require.True(t, win.SetVSync(false))
	win.RenderNow()
	require.False(t, win.frameReady())
	require.True(t, win.holdUntil.IsZero())
	require.True(t, win.SetVSync(true))
	require.False(t, win.frameReady())
	waitFrames(t, win, 3)
}

func TestWindow_RenderNow(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)

	win, err := NewWindow("stall test", kit.NewContext(root), 64, 64)
	require.NoError(t, err)
	defer win.Free()
	win.Show()
	// Submit both buffers before dispatching any release events.
	win.RenderNow()
	win.RenderNow()
	require.True(t, win.bufs[0].busy && win.bufs[1].busy)

	before := win.Frames()
	child.Text = "B"
	child.Invalidate()
	win.RenderNow()
	require.Equal(t, before, win.Frames())

	win.mu.Lock()
	require.True(t, win.renderPending)
	win.mu.Unlock()

	waitFrames(t, win, before+1)
}

func TestSafeDispatch(t *testing.T) {
	h := &hostState{syncMode: true, offers: map[uint32]*wl.DataOffer{}, offerMimes: map[uint32][]string{}}

	proxies := map[string]wl.Dispatcher{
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

func TestHostState_BindOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wl-outputs")
	listener, err := net.Listen("unix", path)
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	display, err := wl.Connect(path)
	require.NoError(t, err)
	defer func() { _ = display.Context().Close() }()

	h := &hostState{display: display, syncMode: true}
	for i := range uint32(12) {
		h.bindOutput(i+1, i+1, func(wl.Proxy, string, uint32) {})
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
	ln, err := net.Listen("unix", filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			defer func() { _ = c.Close() }()
			_, _ = io.Copy(io.Discard, c)
		}
	}()
	display, err := wl.Connect(filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)
	old := configureTimeout
	configureTimeout = 100 * time.Millisecond
	defer func() { configureTimeout = old }()
	h := &hostState{display: display, pendingFD: -1}
	win := &Window{host: h}
	done := make(chan struct{})
	go func() {
		h.waitConfigure(win)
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
	_ = os.Setenv("BUI_GPU", "software")
	release := livelock.Acquire()
	code := m.Run()
	release()
	os.Exit(code)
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
