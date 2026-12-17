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
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/internal/livelock"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	xdg "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"
	"github.com/stretchr/testify/require"
	"github.com/unxed/xkb-go"
	"golang.org/x/sys/unix"
)

func TestSupportedNoDisplay(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	require.False(t, Supported())
}

func TestNewWindowNoDisplay(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	_, err := NewWindow("no display", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.Error(t, err)
	require.Contains(t, err.Error(), "wayland:")
}

func TestWindowSatisfiesHostWindow(t *testing.T) {
	var win kit.HostWindow = &Window{}
	require.NotNil(t, win)
	require.False(t, win.IsOpen())
	w, h := win.GetSize()
	require.Zero(t, w)
	require.Zero(t, h)
}

func TestEncodeStringLength(t *testing.T) {
	for _, s := range []string{"wl_compositor", "wl_shm", "text/plain;charset=utf-8", ""} {
		buf := encodeString(7, 3, s)
		require.Equal(t, uint32(7), binary.LittleEndian.Uint32(buf[0:]))
		size := binary.LittleEndian.Uint32(buf[4:]) >> 16
		require.Equal(t, uint32(len(buf)), size, "message size")
		require.Equal(t, uint32(3), binary.LittleEndian.Uint32(buf[4:])&0xffff, "opcode")
		require.Equal(t, uint32(len(s)+1), binary.LittleEndian.Uint32(buf[8:]), "string length includes the NUL")
		require.Equal(t, uint32(0), uint32(len(buf))%4, "messages are 32-bit aligned")
		if s != "" {
			require.Equal(t, s, string(buf[12:12+len(s)]))
		}
	}
}

func TestMemcpyRect(t *testing.T) {
	const w, h = 6, 4

	src := make([]uint32, w*h)
	for i := range src {
		src[i] = uint32(i + 1)
	}
	dst := make([]byte, w*h*4)
	memcpyRect(dst, w, h, src, w, [4]int{0, 0, 3, 2})

	for y := range h {
		for x := range w {
			got := binary.LittleEndian.Uint32(dst[(y*w+x)*4:])
			want := uint32(0)
			if x < 3 && y < 2 {
				want = src[y*w+x]
			}
			require.Equal(t, want, got, "pixel %d,%d", x, y)
		}
	}
}

func TestBlitDamagePreservesAlternatingBuffers(t *testing.T) {
	const w, h = 8, 6

	px := make([]uint32, w*h)
	for i := range px {
		px[i] = uint32(i)
	}
	a := &Buf{data: make([]byte, w*h*4), w: w, h: h}
	b := &Buf{data: make([]byte, w*h*4), w: w, h: h}

	// the first frame is a full copy
	require.True(t, blitDamage(a, px, w, h, nil, true, nil, 0))
	a.valid = true
	require.Equal(t, pixels(a.data), px)

	// the other buffer holds the frame before this one: full copy
	require.True(t, blitDamage(b, px, w, h, [][4]int{{1, 1, 2, 2}}, true, nil, 0))
	b.valid = true

	// a partial redraw must equal the raster without a full copy
	px[2*w+3] = 0xBEEF
	px[4*w+5] = 0xCAFE
	last := [][4]int{{3, 2, 1, 1}, {5, 4, 1, 1}}
	require.False(t, blitDamage(a, px, w, h, [][4]int{{5, 4, 1, 1}}, false, last, 2))
	require.Equal(t, px, pixels(a.data))
}

func pixels(data []byte) []uint32 {
	out := make([]uint32, len(data)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(data[i*4:])
	}

	return out
}

func TestTimerCapAndAfter(t *testing.T) {
	win := &Window{host: &hostState{wake: make(chan struct{}, 1)}, nextTimer: 1}
	var ids []int

	for range maxTimers {
		id := win.Timer(1)
		require.Greater(t, id, 0)
		ids = append(ids, id)
	}
	require.Equal(t, -1, win.Timer(1), "the C's MAX_TIMERS cap")
	require.Nil(t, win.After(1, func() {}), "host timers share the cap")
	win.CancelTimer(ids[0])
	require.NotNil(t, win.After(1, func() {}), "a cancelled slot is reusable")
}

func TestConfigureSize(t *testing.T) {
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
}

func TestToplevelConfigureStates(t *testing.T) {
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

func TestViewportReappliedOnResize(t *testing.T) {
	win := &Window{host: &hostState{}, open: true, fracUsed: true, lw: 10, lh: 10, w: 10, h: 10, uiScale: 1, rscale: 1}
	win.applyViewport()
	require.Equal(t, 10, win.vpW)
	require.Equal(t, 10, win.vpH)
	win.SetSize(30, 40)
	require.Equal(t, 30, win.lw)
	require.Equal(t, 40, win.lh)
	require.Equal(t, 30, win.vpW, "SetSize must re-apply the viewport destination")
	require.Equal(t, 40, win.vpH)
}

func TestConfigureSizeReappliesViewport(t *testing.T) {
	win := &Window{fracUsed: true, lw: 30, lh: 40, w: 30, h: 40, rscale: 1, vpW: 1, vpH: 1}
	win.configureSize(30, 40)
	require.Equal(t, 30, win.vpW, "an unchanged configure must still re-apply the destination")
	require.Equal(t, 40, win.vpH)
}

func TestCursorShapeFor(t *testing.T) {
	cases := map[int]cursorShape{
		kit.CursorDefault:    shapeDefault,
		kit.CursorEW:         shapeEWResize,
		kit.CursorNS:         shapeNSResize,
		kit.CursorText:       shapeText,
		kit.CursorCrosshair:  shapeCrosshair,
		kit.CursorHand:       shapePointer,
		kit.CursorMove:       shapeMove,
		kit.CursorNESW:       shapeNESWResize,
		kit.CursorNWSE:       shapeNWSEResize,
		kit.CursorNotAllowed: shapeNotAllowed,
		kit.CursorWait:       shapeWait,
		kit.CursorProgress:   shapeProgress,
	}
	for c, want := range cases {
		require.Equal(t, uint32(want), cursorShapeFor(c), "cursor %d", c)
	}
	_, ok := cursorShapes[kit.CursorNone]
	require.False(t, ok, "CursorNone must use wl_pointer.set_cursor(nil)")
}

func TestApplyScale(t *testing.T) {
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
}

func TestKeysymNamesMatchKit(t *testing.T) {
	cases := map[xkb.Keysym]string{
		xkb.KeySpace: "space",
		0xff0d:       "Return",
		0xff1b:       "Escape",
		0xff51:       "Left",
		0xff08:       "BackSpace",
		0xffbe:       "F1",
		'a':          "a",
		'A':          "A",
	}
	for ks, want := range cases {
		require.Equal(t, want, xkb.KeysymGetName(ks), "%#x", ks)
	}
	require.Equal(t, rune(0), xkb.KeysymToUTF32(0xff0d), "control keys are not text")
}

func TestApplyScaleDesignSize(t *testing.T) {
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
}

func TestWMGetValues(t *testing.T) {
	savedOut, savedN := g.outputs, g.noutputs
	savedPointer, savedX, savedY := g.pointerWin, g.px, g.py
	t.Cleanup(func() {
		g.outputs, g.noutputs = savedOut, savedN
		g.pointerWin, g.px, g.py = savedPointer, savedX, savedY
	})
	g.noutputs = 1
	g.outputs[0].w, g.outputs[0].h = 1920, 1080

	win := &Window{uiScale: 1.25, maximized: true, open: true}
	w, h, ok := win.WMGet("screen")
	require.True(t, ok)
	require.Equal(t, float64(1920), w)
	require.Equal(t, float64(1080), h)

	s, _, ok := win.WMGet("scale")
	require.True(t, ok)
	require.Equal(t, 1.25, s)

	state, _, ok := win.WMGet("state")
	require.True(t, ok)
	require.Equal(t, float64(3), state)

	_, layer, ok := win.WMGet("layer")
	require.True(t, ok)
	require.Equal(t, float64(-1), layer)

	g.pointerWin = win
	g.px, g.py = 12, 34
	px, py, ok := win.WMGet("pointer")
	require.True(t, ok)
	require.Equal(t, float64(12), px)
	require.Equal(t, float64(34), py)

	g.noutputs = 0
	g.pointerWin = nil
	_, _, ok = win.WMGet("screen")
	require.False(t, ok)
	_, _, ok = win.WMGet("pointer")
	require.False(t, ok)
	_, _, ok = win.WMGet("pos")
	require.False(t, ok)
}

func TestCursorShapesCoverKit(t *testing.T) {
	for i := kit.CursorDefault; i <= kit.CursorProgress; i++ {
		if i == kit.CursorNone {
			continue
		}
		_, ok := cursorShapes[i]
		require.True(t, ok, "cursor %d", i)
	}
}

// liveHost skips unless a Wayland session is present.
func liveHost(t *testing.T) {
	t.Helper()
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no Wayland display")
	}
	require.True(t, Supported(), "the compositor must accept a toplevel")
}

func TestWaylandWindowLive(t *testing.T) {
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
}

func TestWaylandCursorShapeLive(t *testing.T) {
	liveHost(t)
	if g.cursorShapeManager == nil {
		t.Skip("no wp_cursor_shape_manager_v1")
	}
	if g.pointer == nil {
		t.Skip("no pointer")
	}
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("cursor shape", ctx, 32, 32)
	require.NoError(t, err)
	defer win.Free()
	require.True(t, g.ensureCursorShape(), "the cursor shape device is bound to the pointer")
}

func TestWaylandResizeViewportLive(t *testing.T) {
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

func TestWaylandPresentDamageLive(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)
	ctx := kit.NewContext(root)

	win, err := NewWindow("present test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)
	defer win.Free()

	win.Show()
	render := func(text string, frame int, buf int) {
		waitBufFree(t, win, buf)
		child.Text = text
		child.Invalidate()
		win.RenderNow()
		waitFrames(t, win, frame)

		win.mu.Lock()
		last := win.lastBuf
		win.mu.Unlock()
		require.Equal(t, buf, last, "the two buffers alternate")
		checkPresented(t, win)
	}
	// the first two frames are full copies; the next two reuse each buffer
	render("A", 1, 0)
	render("B", 2, 1)
	render("C", 3, 0)
	render("D", 4, 1)
}

func waitBufFree(t *testing.T, win *Window, i int) {
	t.Helper()

	deadline := time.Now().Add(liveWait)
	for win.bufs[i].busy {
		if time.Now().After(deadline) {
			t.Fatalf("buffer %d never released", i)
		}
		win.Pump()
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

func TestWaylandStalledRenderResumesOnRelease(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)

	win, err := NewWindow("stall test", kit.NewContext(root), 64, 64)
	require.NoError(t, err)
	defer win.Free()
	win.Show()
	waitFrames(t, win, 1)

	for range 20 {
		win.Pump()
		time.Sleep(5 * time.Millisecond)
	}
	win.host.turnMu.Lock()
	for i := range win.bufs {
		win.bufs[i].busy = true
	}
	win.host.turnMu.Unlock()

	before := win.Frames()
	child.Text = "B"
	child.Invalidate()
	win.RenderNow()
	require.Equal(t, before, win.Frames())

	win.mu.Lock()
	require.True(t, win.renderPending)
	buf := win.bufs[1].buffer
	win.mu.Unlock()

	win.host.bufferRelease(win, buf)
	waitFrames(t, win, before+1)
}

func TestNeedsFullCopyTracksMissedDamage(t *testing.T) {
	b := &Buf{}
	require.True(t, needsFullCopy(b, false), "a new buffer starts full")
	b.valid = true
	require.False(t, needsFullCopy(b, false), "a valid buffer takes damage only")

	b.missFull = true
	require.True(t, needsFullCopy(b, false), "a missed full frame forces a copy")

	b.missFull, b.missN = false, 0
	b.addMiss(make([][4]int, maxRects+1))
	require.True(t, needsFullCopy(b, false), "too many missed rects force a copy")
	require.True(t, needsFullCopy(&Buf{valid: true}, true), "this frame is fully damaged")
}

func TestMissedDamageAccumulatesAcrossBuffers(t *testing.T) {
	const w, h = 8, 6
	px := make([]uint32, w*h)
	a := &Buf{data: make([]byte, w*h*4), w: w, h: h}
	b := &Buf{data: make([]byte, w*h*4), w: w, h: h}

	require.True(t, blitDamage(a, px, w, h, nil, true, nil, 0))
	a.valid = true
	b.missFull = true // the other buffer missed the first frame

	px[1], px[2] = 2, 3
	r2 := [][4]int{{1, 0, 2, 1}}
	require.True(t, blitDamage(b, px, w, h, r2, needsFullCopy(b, false), nil, 0))
	b.valid, b.missFull = true, false
	a.addMiss(r2)

	px[3*w+4] = 4
	r3 := [][4]int{{4, 3, 1, 1}}
	require.False(t, needsFullCopy(a, false))
	require.False(t, blitDamage(a, px, w, h, r3, false, a.miss[:], a.missN))
	require.Equal(t, px, pixels(a.data), "a caught both frames missed while b was presented")
}

func TestShortPayloadsAreDropped(t *testing.T) {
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

func TestMalformedMessageClosesFD(t *testing.T) {
	var fds [2]int
	require.NoError(t, unix.Pipe2(fds[:], unix.O_CLOEXEC))
	defer func() { _ = unix.Close(fds[0]) }()
	h := &hostState{syncMode: true}
	safeDispatch(&keyboardProxy{h: h}, 0, fds[1], nil)
	_, err := unix.FcntlInt(uintptr(fds[1]), unix.F_GETFD, 0)
	require.Equal(t, unix.EBADF, err)
}

func TestEncodePadsAndTypes(t *testing.T) {
	buf := encode(3, 5, uint32(7), int32(-1), "abc")
	require.Equal(t, 8+4+4+4+4, len(buf))
	require.Equal(t, uint32(len(buf)<<16|5), wl.Uint32(buf[4:]))
	require.Equal(t, uint32(0xffffffff), wl.Uint32(buf[12:]))
	require.Equal(t, uint32(4), wl.Uint32(buf[16:]))
	require.Equal(t, "abc", string(buf[20:23]))
}

func TestRunDueTimersStopsAfterClose(t *testing.T) {
	win := &Window{open: true, host: &hostState{wake: make(chan struct{}, 1)}}
	h := win.host
	h.windows = []*Window{win}
	var ran []int
	win.After(0, func() {
		ran = append(ran, 1)
		win.mu.Lock()
		win.open = false
		win.mu.Unlock()
	})
	win.After(0, func() { ran = append(ran, 2) })
	time.Sleep(time.Millisecond)
	h.runDueTimers()
	require.Equal(t, []int{1}, ran)
}

func TestSendAsyncDoesNotBlockOnStalledReader(t *testing.T) {
	var p [2]int
	require.NoError(t, unix.Pipe(p[:]))
	defer func() { _ = unix.Close(p[0]) }()

	data := string(make([]byte, 1<<20))
	start := time.Now()
	sendAsync(p[1], data)
	require.Less(t, time.Since(start), time.Second)

	f := os.NewFile(uintptr(p[0]), "r")
	got, err := io.ReadAll(f)
	require.NoError(t, err)
	require.Len(t, got, len(data))
}

func TestWaitConfigureTimesOutBeforeReader(t *testing.T) {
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

func TestPresentDmabufAfterTeardownSkips(t *testing.T) {
	win := &Window{host: &hostState{}}
	require.NotPanics(t, func() { win.host.presentDmabuf(win, &dmabufSet{}, 0) })
}

func TestDmabufPresentCloseStress(t *testing.T) {
	win := &Window{host: &hostState{}, vkBack: &dmaFake{}}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()

		for range 1000 {
			win.host.presentDmabuf(win, &dmabufSet{}, 0)
		}
	}()
	go func() {
		defer wg.Done()

		for range 1000 {
			win.mu.Lock()
			win.vkBack = nil
			win.mu.Unlock()
			win.mu.Lock()
			win.vkBack = &dmaFake{}
			win.mu.Unlock()
		}
	}()
	wg.Wait()
}

// TestMain forces the software renderer so tests never touch a GPU.
func TestMain(m *testing.M) {
	_ = os.Setenv("BUI_GPU", "software")
	release := livelock.Acquire()
	code := m.Run()
	release()
	os.Exit(code)
}
