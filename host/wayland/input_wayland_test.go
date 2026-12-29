//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland input mapping through the protocol handlers.

package wayland

import (
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"github.com/unxed/xkb-go"
)

type inputRecorder struct {
	move, press, release, wheel, key int
	dragX                            int
	text                             string
	keysym                           string
}

type inputRecorderWidget struct {
	rasm.Base

	rec *inputRecorder
}

func (*inputRecorderWidget) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "wl-input-recorder", Flags: rasm.ClsInteractive}
}

func (c *inputRecorderWidget) Press(*input.Event) int {
	c.rec.press++

	return 1
}

func (c *inputRecorderWidget) Drag(e *input.Event) int {
	c.rec.dragX = e.X

	return 1
}

func (c *inputRecorderWidget) Release(*input.Event) int {
	c.rec.release++

	return 1
}

func (c *inputRecorderWidget) PointerMove(*input.Event) int {
	c.rec.move++

	return 1
}

func (c *inputRecorderWidget) Wheel(*input.Event) int {
	c.rec.wheel++

	return 1
}

func (c *inputRecorderWidget) Key(e *input.Event) int {
	c.rec.key++

	c.rec.text, c.rec.keysym = e.Text, e.Keysym

	return 1
}

func TestHostState_PointerMotion(t *testing.T) {
	display := testDisplay(t)
	h := &hostState{display: display, syncMode: true, px: 40, py: 20}

	h.pointer = h.newPointer()
	for _, name := range []string{"zwp_pointer_constraints_v1", "zwp_relative_pointer_manager_v1", "wp_cursor_shape_manager_v1"} {
		h.bindInputGlobal(0, name, 1, func(client.Proxy, string, uint32) {})
	}

	widget := &inputRecorderWidget{rec: &inputRecorder{}}
	n := rasm.InitBase(widget)

	n.Meta.DragCursor = input.CursorNone

	ctx := rasm.NewContext(n)

	defer ctx.Free()

	ctx.WinW, ctx.WinH = 100, 60

	rasm.Layout(n, ctx.RD, rasm.Tight(100, 60)).At(ctx.RD, 0, 0)

	win := &Window{host: h, ctx: ctx, surface: client.NewSurface(display.Context()), rscale: 2}

	h.pointerWin = win
	ctx.SetHost(win)

	t.Run("Hover and wheel before capture", func(t *testing.T) {
		h.pointerMotion(client.PointerMotionEvent{SurfaceX: 20, SurfaceY: 10})
		require.Positive(t, widget.rec.move)
		h.pointerAxis(0, -10, client.PointerAxisSourceWheel)
		require.Positive(t, widget.rec.wheel)
	})

	h.pointerButton(client.PointerButtonEvent{Button: evdevBtnLeft, State: uint32(client.PointerButtonStatePressed)})
	require.Positive(t, widget.rec.press)

	h.pointerMotion(client.PointerMotionEvent{SurfaceX: 26, SurfaceY: 10})
	require.NotNil(t, win.pointerLock)

	lockID := win.pointerLock.ID()
	h.dispatchMsg(lockID, 0, -1, nil)

	require.True(t, win.locked)

	h.pointerMotion(client.PointerMotionEvent{SurfaceX: 1, SurfaceY: 1})

	for range 2 {
		win.relativeMotion(50.25, -5)
	}

	require.InDelta(t, 253.0, h.px, 0)
	require.Equal(t, 253, widget.rec.dragX)
	require.Equal(t, 40, ctx.PointerX)
	h.pointerButton(client.PointerButtonEvent{Button: evdevBtnLeft})
	require.Positive(t, widget.rec.release)
	require.Nil(t, display.Context().GetProxy(lockID))
	require.False(t, win.locked)
	require.InDelta(t, 40.0, h.px, 0)
	require.InDelta(t, 20.0, h.py, 0)
}

func TestHostState_Focus(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 100, 60)
	defer s.Close()

	h := &hostState{}
	win := &Window{host: h, ctx: s.Ctx}
	s.Key("a", "a", 0)
	h.focus(win, true)
	require.Equal(t, "a", s.Ctx.HeldKey())
	h.focus(win, false)
	require.Empty(t, s.Ctx.HeldKey())
}

func TestHostState_KeyboardKey(t *testing.T) {
	if coretest.Live {
		t.Run("WaylandKeyboardLive", func(t *testing.T) {
			liveHost(t)
			t.Setenv("RASM_UI_SCALE", "1")

			win, rec := newInputWindow(t)
			h := win.host

			deadline := time.Now().Add(2 * time.Second)
			for h.xkbState == nil && time.Now().Before(deadline) {
				win.Pump()
				time.Sleep(2 * time.Millisecond)
			}

			require.NotNil(t, h.xkbState, "the compositor sends the XKB keymap")

			h.keyboardEnter(client.KeyboardEnterEvent{Serial: 1, Surface: win.surface})
			require.Same(t, win, h.keyboardWin)

			h.keyboardModifiers(
				client.KeyboardModifiersEvent{},
			) // Start in the first layout regardless of desktop state.
			h.keyboardKey(
				client.KeyboardKeyEvent{Serial: 2, Key: 30, State: uint32(client.KeyboardKeyStatePressed)},
			) // KEY_A
			require.Equal(t, 1, rec.key)
			require.Equal(t, "a", rec.text)
			require.Equal(t, "a", rec.keysym)

			if h.repeatRate > 0 {
				require.Equal(t, uint32(30), h.repeatKey, "a repeating key is held")
			}

			h.keyboardKey(client.KeyboardKeyEvent{Serial: 3, Key: 30, State: uint32(client.KeyboardKeyStateReleased)})
			require.Zero(t, h.repeatKey, "the release stops repeat")

			h.keyboardModifiers(client.KeyboardModifiersEvent{Serial: 4, ModsDepressed: 1}) // Shift
			require.NotZero(t, h.modsNow()&input.Shift)
			h.keyboardKey(client.KeyboardKeyEvent{Serial: 5, Key: 30, State: uint32(client.KeyboardKeyStatePressed)})
			require.Equal(t, "A", rec.text)
			h.keyboardKey(client.KeyboardKeyEvent{Serial: 6, Key: 30, State: uint32(client.KeyboardKeyStateReleased)})
			h.keyboardKey(client.KeyboardKeyEvent{Serial: 7, Key: 30, State: uint32(client.KeyboardKeyStateReleased)})

			h.keyboardLeave(client.KeyboardLeaveEvent{Serial: 8, Surface: win.surface})
			require.Nil(t, h.keyboardWin)
			require.Zero(t, h.repeatKey)
		})
	}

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

func TestHostState_ContactsCancel(t *testing.T) {
	h := &hostState{}
	a := &Window{ctx: rasm.NewContext(rasm.Init(&column.Column{})), open: true}
	b := &Window{ctx: rasm.NewContext(rasm.Init(&column.Column{})), open: true}

	h.contacts = []Contact{{win: a, id: 1}, {win: b, id: 2}}
	h.contactsCancel(a)
	require.Nil(t, h.contacts[0].win)
	require.Same(t, b, h.contacts[1].win)
}

// TestHostState_AttachOffer drops the previous pending offer from the
// maps when a new one supersedes it, so nothing reads a stale mime list.
func TestHostState_AttachOffer(t *testing.T) {
	h := &hostState{offers: map[uint32]*client.DataOffer{}, offerMimes: map[uint32][]string{}}
	old := &client.DataOffer{}
	old.SetID(8)

	h.offers[8] = old
	h.offerMimes[8] = []string{"text/plain"}
	h.pendingOffer = old

	cur := &client.DataOffer{}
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
	offer := &client.DataOffer{}

	h.pendingOffer = offer
	h.acceptMime(offer, "image/png")
	require.Empty(t, h.offerMime)
	h.acceptMime(offer, "UTF8_STRING")
	h.acceptMime(offer, "text/plain")
	h.selectOffer(offer)
	require.Equal(t, "UTF8_STRING", h.offerMime)

	drag := &client.DataOffer{}
	drag.SetID(1)
	h.attachOffer(drag)
	h.acceptMime(drag, "text/uri-list")
	require.Equal(t, "UTF8_STRING", h.offerMime, "the first text mime wins, as the C")
}

func newInputWindow(t *testing.T) (*Window, *inputRecorder) {
	t.Helper()

	rec := &inputRecorder{}
	widget := &inputRecorderWidget{rec: rec}
	root := rasm.Init(&column.Column{})
	n := rasm.InitBase(widget)
	root.Add(n)

	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 64, 64

	rasm.Layout(root, ctx.RD, rasm.Tight(64, 64)).At(ctx.RD, 0, 0)

	rasm.Layout(n, ctx.RD, rasm.Tight(64, 64)).At(ctx.RD, 0, 0)

	win, err := NewWindow("input test", ctx, 64, 64)
	require.NoError(t, err)
	t.Cleanup(win.Free)
	win.Show()
	require.NoError(t, win.RenderNow())

	// the frame's layout is the one the pointer hits
	rasm.Layout(n, ctx.RD, rasm.Tight(64, 64)).At(ctx.RD, 0, 0)

	ctx.Focus = n

	return win, rec
}

func testDisplay(t *testing.T) *client.Display {
	t.Helper()

	path := filepath.Join(t.TempDir(), "wl")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	require.NoError(t, err)

	t.Cleanup(func() { _ = listener.Close() })

	display, err := client.Connect(path)
	require.NoError(t, err)

	t.Cleanup(func() { _ = display.Context().Close() })

	return display
}
