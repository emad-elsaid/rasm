//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	field "github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int)
	go func() { done <- m.Run() }()

	for {
		select {
		case f := <-onMain:
			f()
		case status := <-done:
			os.Exit(status)
		}
	}
}

func mainThread(f func()) {
	done := make(chan struct{})
	onMain <- func() {
		defer close(done)
		f()
	}
	<-done
}

func TestWindow_RunFor(t *testing.T) {
	var err error
	var independent, focused, typed, clipboard, scaleOK, secondAlive bool
	var scale float64
	mainThread(func() {
		input := field.New("", "", field.Opt{})
		first := kit.NewContext(input)
		defer first.Free()
		second := kit.NewContext(field.New("", "", field.Opt{}))
		defer second.Free()
		var a, b *Window
		a, err = NewWindow("First", first, 280, 120)
		if err != nil {
			return
		}
		defer a.Free()
		defer pool()()
		b, err = NewWindow("Second", second, 200, 100)
		if err != nil {
			return
		}
		defer b.Free()
		b.Show()
		a.Show()
		a.RunFor(200 * time.Millisecond)
		independent = a.Handle() != b.Handle() && a.Frames() > 0 && b.Frames() > 0 && a.Raster() != b.Raster()
		scale = a.scale
		backing := get[rect](a.view, "convertRectToBacking:", get[rect](a.view, "bounds"))
		scaleOK = backing.W == float64(a.width) && backing.H == float64(a.height) && first.Scale() == float32(scale)
		click(a, point{20, 60})
		focused = first.Focus == &input.Base && first.Grab == nil
		typed = typeX(a) && input.Edit != nil && input.Edit.Text == "x"
		clipboard = pasteboardRoundTrip()
		a.Close()
		count := b.Frames()
		b.RenderNow()
		secondAlive = b.IsOpen() && b.Frames() > count && len(app.windows) == 1
	})
	require.NoError(t, err)
	t.Logf("AppKit backing scale %.1fx", scale)
	require.True(t, independent, "independent windows on one event loop")
	require.True(t, scaleOK, "backing dimensions")
	require.True(t, focused, "click focuses and releases text field")
	require.True(t, typed, "native key down and up")
	require.True(t, clipboard, "private pasteboard")
	require.True(t, secondAlive, "closing one window preserves its sibling")
}

func click(w *Window, p point) {
	for _, kind := range []int{1, 2} {
		e := send(
			class("NSEvent"),
			"mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			kind,
			p,
			0,
			0.0,
			int(w.Handle()),
			0,
			kind,
			1,
			float32(1),
		)
		send(w.id, "sendEvent:", e)
	}
}

func typeX(w *Window) bool {
	var released bool
	w.ctx.Root.SetEvents(true)
	w.ctx.Tap = func(e kit.Event) {
		if up, ok := e.(kit.KeyReleaseEvent); ok && up.Keysym == "x" {
			released = true
		}
	}

	for _, kind := range []int{10, 11} {
		e := send(
			class("NSEvent"),
			"keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:",
			kind,
			point{},
			0,
			0.0,
			int(w.Handle()),
			0,
			str("x"),
			str("x"),
			false,
			uint16(7),
		)
		send(w.id, "sendEvent:", e)
	}

	return released
}

func pasteboardRoundTrip() bool {
	p := send(class("NSPasteboard"), "pasteboardWithUniqueName")
	defer send(p, "releaseGlobally")
	const value = "é日本🌍\nsecond line"
	writePasteboard(p, value)
	s, ok := readPasteboard(p)

	return ok && s == value
}

func TestWindow_Free(t *testing.T) {
	var err error
	var retained, registered int
	mainThread(func() {
		if err = start(); err != nil {
			return
		}
		defer pool()()
		weak := send(class("NSHashTable"), "weakObjectsHashTable")
		ids := map[objc.ID]int{}

		for i := range 12 {
			drain := pool()
			ctx := kit.NewContext(field.New("", "", field.Opt{}))
			var w *Window
			w, err = NewWindow("Lifecycle", ctx, 180, 80)
			if err != nil {
				ctx.Free()
				drain()

				return
			}
			send(weak, "addObject:", w.view)
			ids[w.view] = i
			w.Show()
			w.RenderNow()
			w.Pump()
			w.Free()
			w.Free()
			ctx.Free()
			send(class("CATransaction"), "flush")
			drain()
		}
		registered = len(app.windows)
		drainClosedViews(weak)

		views := send(weak, "allObjects")

		retained = get[int](views, "count")
		for i := range retained {
			v := send(views, "objectAtIndex:", i)
			t.Logf(
				"view %d: window=%x parent=%x layer=%x",
				ids[v],
				send(v, "window"),
				send(v, "superview"),
				send(v, "layer"),
			)
		}
	})
	require.NoError(t, err)
	require.Zero(t, registered, "registered windows after Free")
	require.Zero(t, retained, "AppKit content views retained after Free")
}

func drainClosedViews(weak objc.ID) {
	end := time.Now().Add(2 * time.Second)

	for {
		drain := pool()
		count := get[int](send(weak, "allObjects"), "count")
		drain()
		if count == 0 || time.Now().After(end) {
			return
		}
		drain = pool()
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.01)
		e := send(app.id, "nextEventMatchingMask:untilDate:inMode:dequeue:", ^uint64(0), until, app.mode, true)
		if e != 0 {
			send(app.id, "sendEvent:", e)
		}
		send(app.id, "updateWindows")
		drain()
	}
}

func TestWindow_UpdateBacking(t *testing.T) {
	var err error
	var sizes [][2]int
	var scales []float32
	mainThread(func() {
		ctx := kit.NewContext(field.New("", "Retina", field.Opt{}))
		defer ctx.Free()
		var w *Window
		w, err = NewWindow("Scale", ctx, 240, 120)
		if err != nil {
			return
		}
		defer w.Free()
		defer pool()()
		w.Show()
		w.RunFor(100 * time.Millisecond)

		bounds := get[rect](w.view, "bounds")
		for _, scale := range []float64{1, 2, 1} {
			w.updateBacking(bounds, scale)
			w.RenderNow()
			if err = w.GPUErr(); err != nil {
				return
			}
			sizes = append(sizes, [2]int{w.raster.Width(), w.raster.Height()})
			scales = append(scales, ctx.Scale())
		}
	})
	require.NoError(t, err)
	require.Equal(t, [][2]int{{240, 120}, {480, 240}, {240, 120}}, sizes)
	require.Equal(t, []float32{1, 2, 1}, scales)
}

func TestNewWindow(t *testing.T) {
	mode := os.Getenv(selection.RendererEnv)
	if mode == "" {
		mode = selection.Software
		t.Setenv(selection.RendererEnv, mode)
	}
	done := make(chan struct{})
	var err error
	var opened, presented, resized, moved, vetoed, closed, restored, fired, canceled bool
	var composed, committed, replaced bool
	onMain <- func() {
		defer close(done)
		input := field.New("", "", field.Opt{})
		ctx := kit.NewContext(input)
		defer ctx.Free()
		prev := ctx.Host
		var w *Window
		w, err = NewWindow("AppKit smoke", ctx, 240, 160)
		if err != nil {
			return
		}
		defer pool()()
		defer w.Free()
		w.Show()
		w.RunFor(100 * time.Millisecond)
		opened = w.IsOpen() && w.Handle() != 0 && get[bool](w.id, "isVisible")
		presented = w.Frames() > 0 && w.RendererName() == mode && w.GPUErr() == nil
		if mode == selection.Metal {
			presented = presented && w.raster.SinkAttached() && send(w.metalLayer, "superlayer") == w.layer
		} else {
			presented = presented && send(w.layer, "contents") != 0
		}
		w.SetSize(320, 200)
		w.After(0, func() { canceled = true }).Stop()
		w.After(time.Millisecond, func() { fired = true })
		w.RunFor(100 * time.Millisecond)
		resized = w.raster.Width() == int(320*w.scale) && w.raster.Height() == int(200*w.scale)
		resized = resized && w.RendererName() == mode && w.GPUErr() == nil
		e := send(class("NSEvent"), "mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			5, point{12, 20}, 0, 0.0, int(w.Handle()), 0, 1, 0, float32(0))
		send(w.view, "mouseMoved:", e)
		moved = ctx.PointerX == int(12*w.scale) && ctx.PointerY == int(180*w.scale)-1
		ctx.FocusNode(input)
		send(w.view, "setMarkedText:selectedRange:replacementRange:", str("にほ"), textRange{Location: 2}, textRange{})
		composed = ctx.ImeComposing() && get[textRange](w.view, "markedRange").Length == 2
		send(w.view, "insertText:replacementRange:", str("日本"), textRange{})
		committed = !ctx.ImeComposing() && input.Edit != nil && input.Edit.Text == "日本"
		ctx.Render(w.raster, w.width, w.height, true)
		caret := get[rect](w.view, "firstRectForCharacterRange:actualRange:", textRange{}, 0)
		send(w.view, "insertText:replacementRange:", str("語"), textRange{1, 1})
		replaced = committed && caret.H > 0 && input.Edit.Text == "日語" && get[textRange](w.view, "selectedRange").Location == 2
		w.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, kit.HostWindow) bool { return false }})
		send(w.id, "performClose:", 0)
		vetoed = w.IsOpen()
		w.SetCallbacks(kit.WindowCallbacks{})
		send(w.id, "performClose:", 0)
		closed = !w.IsOpen()
		w.Free()
		restored = ctx.Host == prev
	}
	<-done
	require.NoError(t, err)
	require.True(t, opened, "visible window")
	require.True(t, presented, "layer image")
	require.True(t, resized, "resized framebuffer")
	require.True(t, moved, "native mouse event")
	require.True(t, composed, "marked text")
	require.True(t, committed, "committed text")
	require.True(t, replaced, "IME caret and replacement range")
	require.True(t, vetoed, "close veto")
	require.True(t, closed, "native close")
	require.True(t, restored, "previous host")
	require.True(t, fired, "timer")
	require.False(t, canceled, "stopped timer")
}
