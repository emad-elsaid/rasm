//go:build linux && !js && live

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestHostState_Present(t *testing.T) {
	liveHost(t)
	t.Setenv("RASM_UI_SCALE", "1")

	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)

	ctx := rasm.NewContext(root)

	win, err := NewWindow("present test", ctx, 64, 64)
	require.NoError(t, err)
	require.NotNil(t, win)

	defer win.Free()

	win.Show()

	render := func(text string, frame int, buf int) {
		waitBufFree(t, win, buf)

		child.Text = text
		child.Invalidate()
		require.NoError(t, win.RenderNow())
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

func TestHostState_EnsureCursorShape(t *testing.T) {
	liveHost(t)

	ctx := rasm.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("cursor shape", ctx, 32, 32)
	require.NoError(t, err)

	defer win.Free()

	if win.host.cursorShapeManager == nil {
		t.Fatal("no wp_cursor_shape_manager_v1")
	}

	if win.host.pointer == nil {
		t.Fatal("no pointer")
	}

	require.True(t, win.host.ensureCursorShape(), "the cursor shape device is bound to the pointer")
}

func TestHostState_PointerButton(t *testing.T) {
	liveHost(t)
	t.Setenv("RASM_UI_SCALE", "1")

	win, rec := newInputWindow(t)

	h := win.host
	h.pointerEnter(client.PointerEnterEvent{Serial: 7, Surface: win.surface, SurfaceX: 8, SurfaceY: 6})
	require.Same(t, win, h.pointerWin)
	require.Equal(t, float64(8), h.px)
	require.Equal(t, float64(6), h.py)
	require.Greater(t, rec.move, 0)

	h.pointerMotion(client.PointerMotionEvent{SurfaceX: 20, SurfaceY: 22})
	require.Equal(t, 20, int(h.px))
	require.Equal(t, 22, int(h.py))

	h.pointerButton(client.PointerButtonEvent{Serial: 8, Button: evdevBtnLeft, State: uint32(client.PointerButtonStatePressed)})
	require.Equal(t, input.Button1, h.buttons)
	require.Greater(t, rec.press, 0)
	h.pointerButton(
		client.PointerButtonEvent{Serial: 9, Button: evdevBtnLeft, State: uint32(client.PointerButtonStateReleased)},
	)
	require.Zero(t, h.buttons)
	require.Greater(t, rec.release, 0)

	h.pointerAxis(0, -10, client.PointerAxisSourceWheel)
	require.Greater(t, rec.wheel, 0)

	h.pointerLeave(client.PointerLeaveEvent{Surface: win.surface})
	require.Nil(t, h.pointerWin)
}

func TestHostState_TouchDown(t *testing.T) {
	liveHost(t)
	t.Setenv("RASM_UI_SCALE", "1")

	win, _ := newInputWindow(t)
	h := win.host

	h.touchDown(client.TouchDownEvent{Serial: 1, Time: 100, Surface: win.surface, Id: 0, X: 10, Y: 12})
	require.NotNil(t, h.contactFind(0))
	h.touchMotion(client.TouchMotionEvent{Time: 110, Id: 0, X: 20, Y: 24})

	c := h.contactFind(0)
	require.NotNil(t, c)
	require.Equal(t, float64(20), c.x)
	h.touchUp(client.TouchUpEvent{Serial: 2, Time: 120, Id: 0})
	require.Nil(t, h.contactFind(0))

	// a cancelled contact frees its slot
	h.touchDown(client.TouchDownEvent{Serial: 3, Time: 130, Surface: win.surface, Id: 1, X: 5, Y: 5})
	require.NotNil(t, h.contactFind(1))
	h.contactsCancel(win)
	require.Nil(t, h.contactFind(1))

	for id := range int32(24) {
		h.touchDown(client.TouchDownEvent{Surface: win.surface, Id: id, X: 5, Y: 5})
	}

	require.NotNil(t, h.contactFind(23))
	h.contactsCancel(win)
	require.Nil(t, h.contactFind(23))
}

func TestHostState_SetupTextInput(t *testing.T) {
	liveHost(t)
	t.Setenv("RASM_UI_SCALE", "1")

	ctx := rasm.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("Rasm ime test", ctx, 64, 64)
	require.NoError(t, err)

	defer win.Free()

	h := win.host
	if h.textInputManager == nil {
		t.Fatal("the compositor has no zwp_text_input_manager_v3")
	}

	require.NotNil(t, h.textInput, "a text input object for the seat")

	if h.primaryManager != nil {
		require.NotNil(t, h.primaryDevice, "a primary selection device for the seat")
	}
}

func TestWindow_SetVSync(t *testing.T) {
	liveHost(t)

	win, err := NewWindow("frame pacing", rasm.NewContext(column.New(column.Opt{})), 64, 64)
	require.NoError(t, err)

	defer win.Free()

	require.True(t, win.VSync())
	require.True(t, win.SetVSync(false))
	win.Show()
	require.NoError(t, win.RenderNow())
	require.Equal(t, 1, win.Frames())
	require.Nil(t, win.frameCB)
	require.True(t, win.SetVSync(true))
	win.RequestFrame(true)

	require.NoError(t, win.RenderNow())
	require.False(t, win.renderPending)
	require.NotNil(t, win.frameCB)
	require.True(t, win.SetVSync(false))
	require.NoError(t, win.RenderNow())
	require.False(t, win.frameReady())
	require.True(t, win.holdUntil.IsZero())
	require.True(t, win.SetVSync(true))
	require.False(t, win.frameReady())

	waitFrames(t, win, 3)
}

func TestWindow_RenderNow(t *testing.T) {
	liveHost(t)
	t.Setenv("RASM_UI_SCALE", "1")

	root := column.New(column.Opt{}).BaseWidget()
	child := button.New("A", button.Opt{})
	root.Add(child)

	win, err := NewWindow("stall test", rasm.NewContext(root), 64, 64)
	require.NoError(t, err)

	defer win.Free()

	win.Show()
	// Submit both buffers before dispatching any release events.
	require.NoError(t, win.RenderNow())
	require.NoError(t, win.RenderNow())
	require.True(t, win.bufs[0].busy && win.bufs[1].busy)

	before := win.Frames()

	child.Text = "B"
	child.Invalidate()
	require.NoError(t, win.RenderNow())
	require.Equal(t, before, win.Frames())

	win.mu.Lock()
	require.True(t, win.renderPending)
	win.mu.Unlock()

	waitFrames(t, win, before+1)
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
