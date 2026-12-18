//go:build linux && !js

// Wayland input mapping through the protocol handlers.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/unxed/xkb-go"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

type inputRecorder struct {
	move, press, release, wheel, key int
	text                             string
	keysym                           string
}

type inputRecorderWidget struct {
	kit.Base
	rec *inputRecorder
}

func (*inputRecorderWidget) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "wl-input-recorder", Flags: kit.ClsInteractive}
}

func (c *inputRecorderWidget) Press(*kit.InputEvent) int {
	c.rec.press++

	return 1
}

func (c *inputRecorderWidget) Release(*kit.InputEvent) int {
	c.rec.release++

	return 1
}

func (c *inputRecorderWidget) PointerMove(*kit.InputEvent) int {
	c.rec.move++

	return 1
}

func (c *inputRecorderWidget) Wheel(*kit.InputEvent) int {
	c.rec.wheel++

	return 1
}

func (c *inputRecorderWidget) Key(e *kit.InputEvent) int {
	c.rec.key++
	c.rec.text, c.rec.keysym = e.Text, e.Keysym

	return 1
}

func newInputWindow(t *testing.T) (*Window, *inputRecorder) {
	t.Helper()
	rec := &inputRecorder{}
	widget := &inputRecorderWidget{rec: rec}
	root := column.New(column.Opt{}).BaseWidget()
	n := kit.InitBase(widget)
	root.Add(n)

	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 64, 64
	root.X, root.Y, root.W, root.H = 0, 0, 64, 64
	n.X, n.Y, n.W, n.H = 0, 0, 64, 64

	win, err := NewWindow("input test", ctx, 64, 64)
	require.NoError(t, err)
	t.Cleanup(win.Free)
	win.Show()
	win.RenderNow()
	// the frame's layout is the one the pointer hits
	n.X, n.Y, n.W, n.H = 0, 0, 64, 64
	ctx.Focus = n

	return win, rec
}

func TestHostState_PointerMotion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wl")
	listener, err := net.Listen("unix", path)
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	display, err := wl.Connect(path)
	require.NoError(t, err)
	defer func() { _ = display.Context().Close() }()
	h := &hostState{display: display, syncMode: true, px: 40, py: 20}

	h.pointer = h.newPointer()
	for _, name := range []string{"zwp_pointer_constraints_v1", "zwp_relative_pointer_manager_v1", "wp_cursor_shape_manager_v1"} {
		h.bindInputGlobal(0, name, 1, func(wl.Proxy, string, uint32) {})
	}

	n := kit.InitBase(&inputRecorderWidget{rec: &inputRecorder{}})
	n.Meta.DragCursor = kit.CursorNone
	ctx := kit.NewContext(n)
	defer ctx.Free()
	ctx.WinW, ctx.WinH, n.W, n.H = 100, 60, 100, 60
	win := &Window{host: h, ctx: ctx, surface: wl.NewSurface(display.Context()), rscale: 2}
	h.pointerWin = win
	ctx.SetHost(win)
	h.pointerButton(wl.PointerButtonEvent{Button: evdevBtnLeft, State: uint32(wl.PointerButtonStatePressed)})
	h.pointerMotion(wl.PointerMotionEvent{SurfaceX: 26, SurfaceY: 10})
	require.NotNil(t, win.pointerLock)
	lockID := win.pointerLock.ID()
	h.dispatchMsg(lockID, 0, -1, nil)
	require.True(t, win.locked)

	h.pointerMotion(wl.PointerMotionEvent{SurfaceX: 1, SurfaceY: 1})

	for range 2 {
		win.relativeMotion(50.25, -5)
	}
	require.Equal(t, 253.0, h.px)
	require.Zero(t, ctx.OffX)
	require.Equal(t, 40, ctx.PointerX)
	h.pointerButton(wl.PointerButtonEvent{Button: evdevBtnLeft})
	require.Nil(t, display.Context().GetProxy(lockID))
	require.False(t, win.locked)
	require.Equal(t, 40.0, h.px)
	require.Equal(t, 20.0, h.py)
}

func TestHostState_PointerButton(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	win, rec := newInputWindow(t)

	h := win.host
	h.pointerEnter(wl.PointerEnterEvent{Serial: 7, Surface: win.surface, SurfaceX: 8, SurfaceY: 6})
	require.Same(t, win, h.pointerWin)
	require.Equal(t, float64(8), h.px)
	require.Equal(t, float64(6), h.py)
	require.Greater(t, rec.move, 0)

	h.pointerMotion(wl.PointerMotionEvent{SurfaceX: 20, SurfaceY: 22})
	require.Equal(t, 20, int(h.px))
	require.Equal(t, 22, int(h.py))

	h.pointerButton(wl.PointerButtonEvent{Serial: 8, Button: evdevBtnLeft, State: uint32(wl.PointerButtonStatePressed)})
	require.Equal(t, kit.Button1, h.buttons)
	require.Greater(t, rec.press, 0)
	h.pointerButton(
		wl.PointerButtonEvent{Serial: 9, Button: evdevBtnLeft, State: uint32(wl.PointerButtonStateReleased)},
	)
	require.Zero(t, h.buttons)
	require.Greater(t, rec.release, 0)

	h.pointerAxis(wl.PointerAxisEvent{Axis: uint32(wl.PointerAxisVerticalScroll), Value: -10})
	require.Greater(t, rec.wheel, 0)

	h.pointerLeave(wl.PointerLeaveEvent{Surface: win.surface})
	require.Nil(t, h.pointerWin)
}

func TestHostState_KeyboardKey(t *testing.T) {
	t.Run("WaylandKeyboardLive", func(t *testing.T) {
		liveHost(t)
		t.Setenv("BUI_UI_SCALE", "1")
		win, rec := newInputWindow(t)
		h := win.host

		deadline := time.Now().Add(2 * time.Second)
		for h.xkbState == nil && time.Now().Before(deadline) {
			win.Pump()
			time.Sleep(2 * time.Millisecond)
		}
		require.NotNil(t, h.xkbState, "the compositor sends the XKB keymap")

		h.keyboardEnter(wl.KeyboardEnterEvent{Serial: 1, Surface: win.surface})
		require.Same(t, win, h.keyboardWin)

		h.keyboardKey(wl.KeyboardKeyEvent{Serial: 2, Key: 30, State: uint32(wl.KeyboardKeyStatePressed)}) // KEY_A
		require.Equal(t, 1, rec.key)
		require.Equal(t, "a", rec.text)
		require.Equal(t, "a", rec.keysym)
		if h.repeatRate > 0 {
			require.Equal(t, uint32(30), h.repeatKey, "a repeating key is held")
		}
		h.keyboardKey(wl.KeyboardKeyEvent{Serial: 3, Key: 30, State: uint32(wl.KeyboardKeyStateReleased)})
		require.Zero(t, h.repeatKey, "the release stops repeat")

		h.keyboardModifiers(wl.KeyboardModifiersEvent{Serial: 4, ModsDepressed: 1}) // Shift
		require.NotZero(t, h.modsNow()&kit.Shift)
		h.keyboardKey(wl.KeyboardKeyEvent{Serial: 5, Key: 30, State: uint32(wl.KeyboardKeyStatePressed)})
		require.Equal(t, "A", rec.text)
		h.keyboardKey(wl.KeyboardKeyEvent{Serial: 6, Key: 30, State: uint32(wl.KeyboardKeyStateReleased)})
		h.keyboardKey(wl.KeyboardKeyEvent{Serial: 7, Key: 30, State: uint32(wl.KeyboardKeyStateReleased)})

		h.keyboardLeave(wl.KeyboardLeaveEvent{Serial: 8, Surface: win.surface})
		require.Nil(t, h.keyboardWin)
		require.Zero(t, h.repeatKey)
	})

	t.Run("KeysymNamesMatchKit", func(t *testing.T) {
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
	})
}

func TestHostState_TouchDown(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	win, _ := newInputWindow(t)
	h := win.host

	h.touchDown(wl.TouchDownEvent{Serial: 1, Time: 100, Surface: win.surface, Id: 0, X: 10, Y: 12})
	require.NotNil(t, h.contactFind(0))
	h.touchMotion(wl.TouchMotionEvent{Time: 110, Id: 0, X: 20, Y: 24})
	c := h.contactFind(0)
	require.NotNil(t, c)
	require.Equal(t, float64(20), c.x)
	h.touchUp(wl.TouchUpEvent{Serial: 2, Time: 120, Id: 0})
	require.Nil(t, h.contactFind(0))

	// a cancelled contact frees its slot
	h.touchDown(wl.TouchDownEvent{Serial: 3, Time: 130, Surface: win.surface, Id: 1, X: 5, Y: 5})
	require.NotNil(t, h.contactFind(1))
	h.contactsCancel(win)
	require.Nil(t, h.contactFind(1))

	for id := range int32(24) {
		h.touchDown(wl.TouchDownEvent{Surface: win.surface, Id: id, X: 5, Y: 5})
	}
	require.NotNil(t, h.contactFind(23))
	h.contactsCancel(win)
	require.Nil(t, h.contactFind(23))
}

func TestHostState_ContactsCancel(t *testing.T) {
	h := &hostState{}
	a := &Window{ctx: kit.NewContext(column.New(column.Opt{})), open: true}
	b := &Window{ctx: kit.NewContext(column.New(column.Opt{})), open: true}
	h.contacts = []Contact{{win: a, id: 1}, {win: b, id: 2}}
	h.contactsCancel(a)
	require.Nil(t, h.contacts[0].win)
	require.Same(t, b, h.contacts[1].win)
}

// TestHostState_AttachOffer drops the previous pending offer from the
// maps when a new one supersedes it, so nothing reads a stale mime list.
func TestHostState_AttachOffer(t *testing.T) {
	h := &hostState{offers: map[uint32]*wl.DataOffer{}, offerMimes: map[uint32][]string{}}
	old := &wl.DataOffer{}
	old.SetID(8)
	h.offers[8] = old
	h.offerMimes[8] = []string{"text/plain"}
	h.pendingOffer = old

	cur := &wl.DataOffer{}
	cur.SetID(9)
	h.offers[9] = cur
	h.attachOffer(cur)

	require.Same(t, cur, h.pendingOffer)
	require.NotContains(t, h.offers, uint32(8))
	require.NotContains(t, h.offerMimes, uint32(8))
	require.Contains(t, h.offers, uint32(9))
}

func TestHostState_AcceptMime(t *testing.T) {
	h := &hostState{}
	offer := &wl.DataOffer{}
	h.pendingOffer = offer
	h.acceptMime(offer, "image/png")
	require.Empty(t, h.offerMime)
	h.acceptMime(offer, "UTF8_STRING")
	require.Equal(t, "UTF8_STRING", h.offerMime)
	h.acceptMime(offer, "text/plain")
	require.Equal(t, "UTF8_STRING", h.offerMime, "the first text mime wins, as the C")
}
