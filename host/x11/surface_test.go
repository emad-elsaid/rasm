//go:build linux && live

// SPDX-License-Identifier: GPL-3.0-or-later

// Live X11 window, clipboard and presentation checks.

package x11

import (
	"encoding/binary"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestWindow_Present(t *testing.T) {
	// Compare GL output with software before and after resizing, then force a presentation failure.
	t.Run("LiveX11GLPresent", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Fatal("no X11 display")
		}

		t.Setenv("RASM_UI_SCALE", "1")
		t.Setenv(selection.RendererEnv, "gl")

		ctx := rasm.NewContext(liveScene())
		ctx.SetAnimations(false)

		win, err := NewWindow("Rasm GL present", ctx, 96, 96)
		require.NoError(t, err)
		require.NotNil(t, win)

		defer win.Free()

		win.Show()
		waitViewable(t, win)

		require.NoError(t, win.SetGPU(true))
		require.NoError(t, win.RenderNow())
		require.True(t, win.GPU())
		require.True(t, win.raster.SinkAttached())
		win.mu.Lock()

		back, ok := win.backend.(*gl.Backend)
		win.mu.Unlock()
		require.True(t, ok)
		require.True(t, back.SurfaceAttached())

		compareGL(t, win, back, "first frame")
		require.True(t, win.SetVSync(false))
		require.NoError(t, win.RenderNow())
		compareGL(t, win, back, "unpaced frame")
		require.True(t, win.SetVSync(true))

		// the EGL window surface follows ConfigureNotify and the FBO follows the
		// stream's viewport; both must still match software
		win.SetSize(120, 100)
		win.sync()
		require.NoError(t, win.RenderNow())
		compareGL(t, win, back, "resized frame")

		// force a present failure: the host must drop the presenter and paint
		// the next frame with the software raster
		back.Detach()
		require.ErrorIs(t, win.RenderNow(), gl.ErrNoWindowSurface)
		require.False(t, win.GPU(), "a failed present falls back to software")
		require.False(t, win.raster.SinkAttached())

		require.NoError(t, win.RenderNow())

		ww, hh := win.GetSize()

		captured := captureWindow(t, win, ww, hh)
		for i, v := range captured {
			require.Equalf(t, win.raster.Pixels()[i]&0x00FFFFFF, v,
				"software fallback pixel %d at %dx%d", i, ww, hh)
		}

		win.Close()
		require.False(t, win.IsOpen())
	})

	// Compare Vulkan output with software across a resize, then close the backend to test fallback.
	t.Run("LiveX11VulkanPresent", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Fatal("no X11 display")
		}

		t.Setenv("RASM_UI_SCALE", "1")
		t.Setenv(selection.RendererEnv, "vulkan")

		ctx := rasm.NewContext(liveScene())
		ctx.SetAnimations(false)

		win, err := NewWindow("Rasm Vulkan present", ctx, 96, 96)
		require.NoError(t, err)
		require.NotNil(t, win)

		defer win.Free()

		win.Show()
		waitViewable(t, win)

		require.NoError(t, win.SetGPU(true))
		require.NoError(t, win.RenderNow())
		require.True(t, win.GPU())
		require.True(t, win.raster.SinkAttached())
		win.mu.Lock()

		back, ok := win.backend.(*vulkan.Backend)
		win.mu.Unlock()
		require.True(t, ok)
		require.True(t, back.SurfaceAttached())

		compareVK(t, win, back, "first frame")

		accepted := win.SetVSync(false)
		require.Equal(t, !accepted, win.VSync())
		require.NoError(t, win.RenderNow())
		compareVK(t, win, back, "after pacing request")
		require.True(t, win.SetVSync(true))

		win.SetSize(120, 100)
		win.sync()
		require.NoError(t, win.RenderNow())
		compareVK(t, win, back, "resized frame")

		// a closed presenter makes the next Present fail: the host drops the
		// sink and renders the following frame with the software raster.
		back.Close()
		require.ErrorIs(t, win.RenderNow(), vulkan.ErrNoWindowSurface)
		require.False(t, win.GPU(), "a failed present falls back to software")
		require.False(t, win.raster.SinkAttached())

		require.NoError(t, win.RenderNow())

		ww, hh := win.GetSize()

		captured := captureWindow(t, win, ww, hh)
		for i, v := range captured {
			require.Equalf(t, win.raster.Pixels()[i]&0x00FFFFFF, v,
				"software fallback pixel %d at %dx%d", i, ww, hh)
		}

		win.Close()
		require.False(t, win.IsOpen())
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
			t.Fatal("no X11 display")
		}

		t.Setenv("RASM_UI_SCALE", "1")

		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
		ctx.Clipboard.Set("") // another test's fallback must not satisfy the read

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

			if got = ctx.Clipboard.Get(); got == "from outside" {
				break
			}

			if time.Now().After(deadline) {
				break
			}

			time.Sleep(10 * time.Millisecond)
		}

		require.Equal(t, "from outside", got)

		win.SetClipboardBudget(3)

		text, ok := win.ClipGet()
		require.False(t, ok)
		require.Empty(t, text)
		win.SetClipboardBudget(0)
		ctx.Clipboard.Set("owned text")
		require.Equal(t, "owned text", ctx.Clipboard.Get())
	})

	t.Run("X11ClipboardNoneLive", func(t *testing.T) {
		if os.Getenv("DISPLAY") == "" || !Supported() {
			t.Fatal("no X11 display")
		}

		t.Setenv("RASM_UI_SCALE", "1")

		ctx := rasm.NewContext(rasm.Init(&column.Column{}))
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
		require.Less(t, time.Since(start), win.ClipboardTimeout())
	})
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

func TestWindow_Data(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Fatal("no X11 display")
	}

	t.Setenv("RASM_UI_SCALE", "1")

	ctx := rasm.NewContext(rasm.Init(&column.Column{}))
	win, err := NewWindow("host data", ctx, 32, 32)
	require.NoError(t, err)
	require.NotNil(t, win)

	defer win.Free()

	require.Same(t, win, ctx.Host.Data().(*Window), "BK_window_new installs the window as host data")
}

func TestWindow_Pump(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Fatal("no X11 display")
	}

	t.Setenv("RASM_UI_SCALE", "1")

	var r Runtime

	a, err := r.NewWindowWithRenderer("pump a", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32, "")
	require.NoError(t, err)

	defer a.Free()

	b, err := r.NewWindowWithRenderer("pump b", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32, "")
	require.NoError(t, err)

	defer b.Free()

	standalone, err := NewWindow("standalone", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
	require.NoError(t, err)

	defer standalone.Free()

	a.Show()
	b.Show()
	standalone.Show()
	require.Equal(t, 2, a.Pump())
	require.Equal(t, 1, standalone.Pump())

	r.Quit()
	require.True(t, a.isQuitting())
	require.True(t, b.isQuitting())
	require.False(t, standalone.isQuitting())
}

func TestWindow_RenderNow(t *testing.T) {
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Fatal("no X11 display")
	}

	t.Setenv("RASM_UI_SCALE", "1")

	root := rasm.Init(&column.Column{})
	child := rasm.Init(&button.Button{Caption: text.Text{Text: "A"}})
	root.Add(child)

	ctx := rasm.NewContext(root)

	win, err := NewWindow("present test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)

	defer win.Free()

	win.Show()
	waitViewable(t, win)
	require.NoError(t, win.RenderNow())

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
	child.Caption.SetText("B")
	require.NoError(t, win.RenderNow())
	compare()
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

func TestWindow_WatchOutputs(t *testing.T) {
	events, failures := len(xgb.NewEventFuncs), len(xgb.NewErrorFuncs)
	w := newCursorWindow(t)

	defer w.ctx.Free()
	defer w.Free()

	require.Len(t, xgb.NewEventFuncs, events)
	require.Len(t, xgb.NewErrorFuncs, failures)

	if !w.nextOutputCheck.IsZero() {
		_, err := randr.GetCrtcInfo(w.conn, 0, 0).Reply()
		require.Error(t, err, "a disappearing CRTC still completes its request")

		w.nextOutputCheck = time.Now().Add(-time.Second)
		require.NoError(t, w.RenderNow())
		require.True(t, w.nextOutputCheck.After(time.Now()))
	}
}

func TestWindow_SendSelection(t *testing.T) {
	owner := newCursorWindow(t)
	defer owner.ctx.Free()
	defer owner.Free()

	reader := newCursorWindow(t)

	defer reader.ctx.Free()
	defer reader.Free()

	rq := &xproto.SelectionRequestEvent{
		Requestor: reader.xid, Property: reader.atoms.rasmSel, Target: reader.atoms.utf8,
	}

	owner.ClipSet(strings.Repeat("a", owner.requestBytes()+1))
	require.True(t, owner.sendSelection(rq))
	owner.ClipSet("replacement")
	require.False(t, owner.sendSelection(rq))

	rq.Target = reader.atoms.targets
	require.False(t, owner.sendSelection(rq))

	rq.Property = reader.atoms.targets
	require.True(t, owner.sendSelection(rq))
}

// liveScene is a mostly flat Rasm scene: one panel header and three meters.
func liveScene() *rasm.Base {
	root := rasm.Init(&column.Column{})
	panel := rasm.Init(&panel.Panel{Title: text.Text{Text: "GL live"}})

	body := &panel.Body

	for range 3 {
		line := rasm.Init(&row.Row{})
		m := &progress.Progress{Factor: 0.7, Caption: text.Text{Text: "70%"}}

		line.Add(m)
		line.SetItem(m, flex.Item{})
		body.Add(line)
	}

	root.Add(panel)

	return &root.Base
}

// compareNonEdge returns the non-edge pixel count and worst channel difference.
func compareNonEdge(got, want []uint32, w int) (count, worst int) {
	h := min(len(got), len(want)) / w

	for y := range h {
		for x := range w {
			if edgePixel(got, x, y, w, h) || edgePixel(want, x, y, w, h) {
				continue
			}

			i := y*w + x
			count++

			for s := 0; s < 24; s += 8 {
				if d := channel(got[i], s) - channel(want[i], s); d > worst || -d > worst {
					if d < 0 {
						d = -d
					}

					worst = d
				}
			}
		}
	}

	return count, worst
}

// frameDiff returns the mean RGB difference and the count of pixels whose
// worst channel differs by more than 24.
func frameDiff(got, want []uint32) (mean float64, bad int) {
	n := min(len(got), len(want))
	if n == 0 {
		return 0, 0
	}

	var sum int64

	for i := range n {
		worst := 0

		for s := 0; s < 24; s += 8 {
			d := channel(got[i], s) - channel(want[i], s)
			if d < 0 {
				d = -d
			}

			sum += int64(d)

			worst = max(worst, d)
		}

		if worst > 24 {
			bad++
		}
	}

	return float64(sum) / float64(n*3), bad
}

// distinctColors counts the distinct RGB values in a frame.
func distinctColors(px []uint32) int {
	seen := make(map[uint32]struct{}, 16)
	for _, v := range px {
		seen[v&0x00FFFFFF] = struct{}{}
	}

	return len(seen)
}

func channel(v uint32, shift int) int {
	return int(v >> shift & 0xFF)
}

func edgePixel(px []uint32, x, y, w, h int) bool {
	i := y*w + x
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w || ny >= h {
			continue
		}

		j := ny*w + nx
		for s := 0; s < 24; s += 8 {
			if channel(px[i], s)-channel(px[j], s) > 8 ||
				channel(px[j], s)-channel(px[i], s) > 8 {
				return true
			}
		}
	}

	return false
}

func compareGL(t *testing.T, win *Window, back *gl.Backend, what string) {
	t.Helper()

	ww, hh := win.GetSize()
	ref := gpu.NewRaster(ww, hh)
	_, err := rasm.NewContext(liveScene()).Render(ref, ww, hh, true)
	require.NoError(t, err)

	// the surface follows the resize asynchronously: poll briefly
	var (
		got          []uint32
		count, worst int
	)

	deadline := time.Now().Add(2 * time.Second)

	for {
		got = make([]uint32, ww*hh)
		require.NoError(t, back.ReadSurfacePixels(got))

		fw, fh := back.FrameSize()
		require.Equal(t, ww, fw, "%s frame width", what)
		require.Equal(t, hh, fh, "%s frame height", what)

		count, worst = compareNonEdge(got, ref.Pixels(), ww)
		if count > ww*hh*6/10 || time.Now().After(deadline) {
			break
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Logf("%s window %dx%d: edge-free pixels=%d worst channel diff=%d",
		what, ww, hh, count, worst)
	require.Greater(t, count, ww*hh*6/10, "%s: too few edge-free pixels", what)
	require.LessOrEqual(t, worst, 4, "%s: edge-free pixels must match", what)

	mean, bad := frameDiff(got, ref.Pixels())
	t.Logf("%s mean channel diff %.4f, %d/%d pixels over tolerance",
		what, mean, bad, ww*hh)
	require.Less(t, mean, 2.2, "%s: mean RGB difference", what)
	require.Less(t, float64(bad)/float64(ww*hh), 0.08, "%s: over-tolerance share", what)
	require.Greater(t, distinctColors(got), 8, "%s: the window drew a real frame", what)
}

func compareVK(t *testing.T, win *Window, back *vulkan.Backend, what string) {
	t.Helper()

	ww, hh := win.GetSize()
	fw, fh := back.FrameSize()
	require.Equal(t, ww, fw, "%s frame width", what)
	require.Equal(t, hh, fh, "%s frame height", what)

	ref := gpu.NewRaster(ww, hh)
	_, err := rasm.NewContext(liveScene()).Render(ref, ww, hh, true)
	require.NoError(t, err)

	want := ref.Pixels()

	// the WSI copy reaches the window asynchronously: poll briefly.
	var (
		got  []uint32
		mean float64
	)

	deadline := time.Now().Add(2 * time.Second)

	for {
		got = captureWindow(t, win, ww, hh)
		mean, _ = frameDiff(got, want)

		if mean < 2.2 || time.Now().After(deadline) {
			break
		}

		time.Sleep(20 * time.Millisecond)
	}

	count, worst := compareNonEdge(got, want, ww)
	t.Logf("%s window %dx%d: edge-free pixels=%d worst channel diff=%d",
		what, ww, hh, count, worst)
	require.Greater(t, count, ww*hh*6/10, "%s: too few edge-free pixels", what)
	require.LessOrEqual(t, worst, 4, "%s: edge-free pixels must match", what)

	mean, bad := frameDiff(got, want)
	t.Logf("%s mean channel diff %.4f, %d/%d pixels over tolerance",
		what, mean, bad, ww*hh)
	require.Less(t, mean, 2.2, "%s: mean RGB difference", what)
	require.Less(t, float64(bad)/float64(ww*hh), 0.08, "%s: over-tolerance share", what)
	require.Greater(t, distinctColors(got), 8, "%s: the window drew a real frame", what)

	// the offscreen readback stays the reference and uses the target's
	// byte order (BGRA on X11), so it must match the same raster too.
	frame := make([]uint32, ww*hh)
	require.NoError(t, back.ReadFrame(frame))

	fmean, fbad := frameDiff(frame, want)
	t.Logf("%s offscreen frame mean channel diff %.4f, %d/%d pixels over tolerance",
		what, fmean, fbad, ww*hh)
	require.Less(t, fmean, 2.2, "%s: offscreen mean RGB difference", what)
	require.Less(t, float64(fbad)/float64(ww*hh), 0.08, "%s: offscreen over-tolerance share", what)
}

func newCursorWindow(t *testing.T) *Window {
	t.Helper()

	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Fatal("no X11 display")
	}

	win, err := NewWindow("cursor test", rasm.NewContext(rasm.Init(&column.Column{})), 32, 32)
	require.NoError(t, err)

	return win
}

func TestWindow_SetCursor(t *testing.T) {
	t.Run("SetCursorAfterFreeDoesNotPanic", func(t *testing.T) {
		win := newCursorWindow(t)
		win.Free()
		require.NotPanics(t, func() {
			win.mu.Lock()

			win.xid = 1 // a SetCursor that passed the open check before Free ran
			win.mu.Unlock()
			win.applyCursor(input.CursorProgress)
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
					win.SetCursor(i % (input.CursorProgress + 1))
				}
			})
		}

		win.Free()
		wg.Wait()
	})
}
