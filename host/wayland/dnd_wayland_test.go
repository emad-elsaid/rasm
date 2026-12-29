//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Drag-and-drop tests: synthetic wl_data_device events and payload parsing.

package wayland

import (
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

func TestHostState_DragEnter(t *testing.T) {
	t.Run("DragEnterMotionDropURIList", func(t *testing.T) {
		h, d, events := dndFixture(t)

		h.offerMimes[9] = []string{"text/plain;charset=utf-8", "text/uri-list"}
		// a drag from this process: the payload is local, no pipe round-trip
		h.dragSource = &client.DataSource{}
		h.dragText = "tip"
		h.dragURIs = []string{"file:///tmp/a.txt", "file:///tmp/b%20c.txt"}

		d.Dispatch(1, -1, enterBytes(42, 5, 12.5, 7.25, 9))
		require.Len(t, *events, 1)

		enter := (*events)[0]
		require.Equal(t, DragEnter, enter.Phase)
		require.InDelta(t, 12.5, enter.X, 0)
		require.InDelta(t, 7.25, enter.Y, 0)
		require.Equal(t, "text/uri-list", enter.Mime, "URI lists win over text")

		d.Dispatch(3, -1, motionBytes(20, 30))
		require.Len(t, *events, 2)
		require.Equal(t, DragMotion, (*events)[1].Phase)
		require.InDelta(t, 20, (*events)[1].X, 0)

		d.Dispatch(4, -1, nil)
		require.Len(t, *events, 3)

		drop := (*events)[2]
		require.Equal(t, DragDrop, drop.Phase)
		require.Equal(t, "text/uri-list", drop.Mime)
		require.Equal(t, "file:///tmp/a.txt\r\nfile:///tmp/b%20c.txt\r\n", drop.Text)
		require.Equal(t, h.dragURIs, drop.URIs)
		require.Nil(t, h.drag, "the drop ends the drag")
	})

	t.Run("DragEnterWithoutATextMimeIsIgnored", func(t *testing.T) {
		h, d, events := dndFixture(t)

		h.offerMimes[9] = []string{"image/png"}

		d.Dispatch(1, -1, enterBytes(1, 5, 0, 0, 9))
		require.Empty(t, *events)
		require.Nil(t, h.drag)
	})

	t.Run("DragEnterUnknownSurfaceIsIgnored", func(t *testing.T) {
		h, d, events := dndFixture(t)

		h.offerMimes[9] = []string{"text/plain"}

		d.Dispatch(1, -1, enterBytes(1, 77, 0, 0, 9))
		require.Empty(t, *events)
		require.Nil(t, h.drag)
	})

	// TestDragEnterUnacceptableOfferDropsStaleDrag covers a missed leave: a new
	// enter the destination cannot take must not leave the old drag alive, or a
	// later drop would deliver the old payload.
	t.Run("DragEnterUnacceptableOfferDropsStaleDrag", func(t *testing.T) {
		h, d, events := dndFixture(t)

		h.offerMimes[9] = []string{"text/plain"}

		d.Dispatch(1, -1, enterBytes(1, 5, 0, 0, 9))
		require.NotNil(t, h.drag)

		other := &client.DataOffer{}
		other.SetID(10)

		h.offers[10] = other
		h.offerMimes[10] = []string{"image/png"}

		d.Dispatch(1, -1, enterBytes(2, 5, 0, 0, 10))
		require.Nil(t, h.drag, "the stale drag is gone")
		require.Len(t, *events, 1, "only the first enter reached the handler")

		_, kept := h.offers[9]
		require.False(t, kept, "the stale offer is forgotten")

		d.Dispatch(4, -1, nil)
		require.Len(t, *events, 1, "a drop after the ignored enter delivers nothing")
	})
}

func TestHostState_DragLeave(t *testing.T) {
	h, d, events := dndFixture(t)

	h.offerMimes[9] = []string{"text/plain;charset=utf-8"}

	d.Dispatch(1, -1, enterBytes(1, 5, 1, 2, 9))
	require.NotNil(t, h.drag)
	d.Dispatch(2, -1, nil)
	require.Nil(t, h.drag)
	require.Len(t, *events, 2)
	require.Equal(t, DragLeave, (*events)[1].Phase)
}

func TestHostState_DragDrop(t *testing.T) {
	t.Run("local offer exceeds receiving window budget", func(t *testing.T) {
		h, dev, events := dndFixture(t)
		h.windows[0].SetClipboardBudget(3)

		h.offerMimes[9] = []string{"text/uri-list"}
		h.dragSource = &client.DataSource{}
		h.dragURIs = []string{"file:///tmp/a"}

		dev.Dispatch(1, -1, enterBytes(42, 5, 1, 1, 9))
		dev.Dispatch(4, -1, nil)
		require.Len(t, *events, 2)
		require.Equal(t, DragDrop, (*events)[1].Phase)
		require.Empty(t, (*events)[1].Text)
		require.Empty(t, (*events)[1].URIs)
		require.Nil(t, h.drag)
	})

	t.Run("local paths routed to the editor in device pixels", func(t *testing.T) {
		var paths []string

		field := rasm.Init(&textarea.Textarea{OnDropFiles: func(files []string) { paths = files }})
		s := coretest.New(rasm.Init(&column.Column{Padding: 20, Content: []rasm.Widget{field}}), 400, 300)

		defer s.Close()

		s.Frame()

		h, dev, _ := dndFixture(t)
		win := h.windows[0]
		win.SetDragHandler(nil)

		win.ctx, win.rscale = s.Ctx, 2
		h.offerMimes[9] = []string{"text/uri-list"}

		h.dragSource = &client.DataSource{}
		h.dragURIs = []string{
			"file:///tmp/a%20b", "file://localhost/tmp/c", "file:relative",
			"file://remote/share", "https://example.org/file", "file:///tmp/%00",
		}

		dev.Dispatch(1, -1, enterBytes(42, 5, float32(field.Box().X+4)/2, float32(field.Box().Y+4)/2, 9))
		dev.Dispatch(4, -1, nil)
		require.Equal(t, []string{"/tmp/a b", "/tmp/c"}, paths)
	})

	_, d, events := dndFixture(t)
	d.Dispatch(4, -1, nil)
	d.Dispatch(3, -1, motionBytes(1, 1))
	d.Dispatch(2, -1, nil)
	require.Empty(t, *events)
}

func TestDragMime(t *testing.T) {
	require.Equal(t, "text/uri-list", dragMime([]string{"text/plain", "text/uri-list"}))
	require.Equal(t, "text/plain;charset=utf-8", dragMime([]string{"UTF8_STRING", "text/plain;charset=utf-8"}))
	require.Equal(t, "UTF8_STRING", dragMime([]string{"image/png", "UTF8_STRING"}))
	require.Empty(t, dragMime([]string{"image/png"}))
}

func TestParseURIList(t *testing.T) {
	text := "# comment\r\nfile:///a\r\n\r\nfile:///b%20c\r\n"
	require.Equal(t, []string{"file:///a", "file:///b%20c"}, parseURIList(text))
	require.Empty(t, parseURIList(""))
	require.Equal(t, []string{"file:///a"}, parseURIList("file:///a")) // no trailing newline
}

func TestWindow_DragStart(t *testing.T) {
	t.Run("DragStartGuards", func(t *testing.T) {
		require.False(t, (*Window)(nil).DragStart("x", nil))
		require.False(t, (&Window{}).DragStart("x", nil), "no host")

		h := &hostState{}
		w := &Window{host: h, open: true}
		require.False(t, w.DragStart("", nil), "nothing to offer")
		require.False(t, w.DragStart("x", nil), "no data device manager")

		h.dataManager = &client.DataDeviceManager{}
		h.dataDevice = &dataDevice{h: h}
		w.surface = &client.Surface{}
		require.False(t, w.DragStart("x", nil), "start_drag needs an input serial")
	})

	if !coretest.Live {
		return
	}

	t.Run("WaylandDragLive", func(t *testing.T) {
		liveHost(t)

		win, _ := newInputWindow(t)
		h := win.host

		if h.dataDevice == nil {
			t.Fatal("no wl_data_device")
		}

		wait := func(event string, condition func() bool) {
			deadline := time.Now().Add(liveWait)

			for !condition() {
				require.NoError(t, h.err())
				require.True(t, time.Now().Before(deadline), "timed out waiting for %s", event)
				win.Pump()
				time.Sleep(time.Millisecond)
			}
		}

		if socket := os.Getenv("RASM_SWAY_TEST_SOCKET"); socket != "" {
			cursor := func(cmd *exec.Cmd) {
				cmd.Env = append(os.Environ(), "SWAYSOCK="+socket)

				out, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s", out)
			}

			wait("frame", func() bool { return win.frameCB == nil })
			cursor(exec.CommandContext(t.Context(), "swaymsg", "seat seat0 cursor set 512 384"))
			wait("pointer focus", func() bool { return h.pointerWin == win })
			cursor(exec.CommandContext(t.Context(), "swaymsg", "seat seat0 cursor press button1"))

			defer cursor(exec.CommandContext(t.Context(), "swaymsg", "seat seat0 cursor release button1"))

			wait("press", func() bool { return h.buttons == input.Button1 })
			require.True(t, win.DragStart("hello", []string{"file:///tmp/a"}))
			cursor(exec.CommandContext(t.Context(), "swaymsg", "seat seat0 cursor move 1 0"))
			wait("drag entry", func() bool { return h.drag != nil && h.drag.win == win })

			return
		}

		wait("input focus and serial", func() bool {
			return (h.keyboardWin == win || h.pointerWin == win) && h.lastSerial() != 0
		})
		require.True(t, win.DragStart("hello", []string{"file:///tmp/a"}))
	})
}

func TestHostState_DragPayload(t *testing.T) {
	t.Run("DragPayload", func(t *testing.T) {
		h := &hostState{dragText: "hello", dragURIs: []string{"file:///a", "file:///b"}}
		require.Equal(t, "hello", h.dragPayload("text/plain"))
		require.Equal(t, "file:///a\r\nfile:///b\r\n", h.dragPayload("text/uri-list"))

		h.dragURIs = nil
		require.Empty(t, h.dragPayload("text/uri-list"), "no URIs is an empty list")
	})

	// Race test: asserts nothing, run with -race.
	t.Run("DragStateConcurrency", func(t *testing.T) {
		h := &hostState{dragText: "x"}
		src := &client.DataSource{}
		win := &Window{}

		var wg sync.WaitGroup

		wg.Add(2)

		go func() {
			defer wg.Done()

			for i := range 500 {
				h.setSerial(uint32(i + 1))
				h.setDragSource(src, win)
			}
		}()
		go func() {
			defer wg.Done()

			for range 500 {
				_, _ = h.dragOrigin()
				_ = h.lastSerial()
				_ = h.dragPayload("text/plain")
				h.clearDragSource(src)
			}
		}()

		wg.Wait()
	})
}

func putFixed(buf []byte, v float32) {
	client.PutFixed(buf, float64(v))
}

func enterBytes(serial, surfaceID uint32, x, y float32, offerID uint32) []byte {
	buf := make([]byte, 20)
	client.PutUint32(buf[0:], serial)
	client.PutUint32(buf[4:], surfaceID)
	putFixed(buf[8:], x)
	putFixed(buf[12:], y)
	client.PutUint32(buf[16:], offerID)

	return buf
}

func motionBytes(x, y float32) []byte {
	buf := make([]byte, 12)
	client.PutUint32(buf[0:], 123)
	putFixed(buf[4:], x)
	putFixed(buf[8:], y)

	return buf
}

// dndFixture is a loop-synchronous host with one window and one drag offer.
func dndFixture(t *testing.T) (*hostState, *dataDevice, *[]rasm.DragEvent) {
	t.Helper()

	h := &hostState{syncMode: true, offers: map[uint32]*client.DataOffer{}, offerMimes: map[uint32][]string{}}
	win := &Window{host: h, ctx: rasm.NewContext(rasm.Init(&column.Column{})), open: true, surface: &client.Surface{}}
	win.surface.SetID(5)

	h.windows = []*Window{win}

	offer := &client.DataOffer{}
	offer.SetID(9)

	h.offers[9] = offer

	d := &dataDevice{h: h}

	h.dataDevice = d

	var events []rasm.DragEvent

	win.SetDragHandler(func(e rasm.DragEvent) { events = append(events, e) })

	return h, d, &events
}
