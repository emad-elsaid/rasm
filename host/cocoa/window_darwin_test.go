//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

// shared: AppKit tests submit work to the process main thread.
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
	t.Run("live resize failure", func(t *testing.T) {
		t.Setenv(selection.RendererEnv, selection.Software)

		failure := errors.New("resize failed")

		var err, reported error

		mainThread(func() {
			ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))
			defer ctx.Free()

			ctx.OnRenderError = func(e error) { reported = e }

			var w *Window

			w, err = NewWindow("Resize", ctx, 180, 80)
			if err != nil {
				return
			}
			defer w.Free()

			w.Show()
			w.After(0, func() {
				w.raster.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})
				w.Request()
				w.tick(time.Now())
			})

			err = w.RunFor(time.Second)
		})
		require.ErrorIs(t, err, failure)
		require.NoError(t, reported)
	})

	var (
		err                                                          error
		independent, focused, typed, clipboard, scaleOK, secondAlive bool
		scale                                                        float64
	)

	mainThread(func() {
		input := textfield.New("", "", textfield.Opt{})
		first := rasm.NewContext(input)

		defer first.Free()

		second := rasm.NewContext(textfield.New("", "", textfield.Opt{}))

		defer second.Free()

		var a, b *Window

		app := NewApplication()

		a, err = app.NewWindow("First", first, 280, 120)
		if err != nil {
			return
		}
		defer a.Free()
		defer pool()()

		b, err = app.NewWindow("Second", second, 200, 100)
		if err != nil {
			return
		}
		defer b.Free()

		b.Show()
		a.Show()

		if err = a.RunFor(200 * time.Millisecond); err != nil {
			return
		}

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

		err = b.RenderNow()
		secondAlive = b.IsOpen() && b.Frames() > count && len(b.app.windows) == 1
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

func TestWindow_RequestFrame(t *testing.T) {
	var (
		err                    error
		frames                 int
		linked, released, quit bool
	)

	mainThread(func() {
		ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))
		defer ctx.Free()

		var w *Window

		w, err = NewWindow("Display callbacks", ctx, 180, 80)
		if err != nil {
			return
		}
		defer w.Free()

		w.Show()

		if err = w.RunFor(100 * time.Millisecond); err != nil {
			return
		}

		w.SetCallbacks(rasm.WindowCallbacks{OnFrame: func(any, rasm.HostWindow) {
			frames++
			if frames == 1 {
				w.RequestFrame(true)

				return
			}

			linked = w.link.id != 0
			time.AfterFunc(30*time.Millisecond, w.Quit)
		}})

		worker := time.AfterFunc(30*time.Millisecond, func() {
			w.After(time.Millisecond, func() {
				time.AfterFunc(30*time.Millisecond, func() { w.RequestFrame(true) })
			})
		})

		defer worker.Stop()

		start := time.Now()

		err = w.RunFor(3 * time.Second)
		quit = time.Since(start) < 2*time.Second
		released = w.link.id == 0
	})
	require.NoError(t, err)
	require.Equal(t, 2, frames)
	require.True(t, linked, "second frame driven by Core Video")
	require.True(t, quit, "worker quit interrupted idle wait")
	require.True(t, released, "link released after loop exit")
}

func TestWindow_Pace(t *testing.T) {
	var (
		err              error
		attempts, frames int
		elapsed          time.Duration
		idle             time.Time
	)

	mainThread(func() {
		ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))
		defer ctx.Free()

		w, openErr := NewWindow("Display fallback", ctx, 180, 80)
		if openErr != nil {
			err = openErr

			return
		}
		defer w.Free()

		w.Show()

		if err = w.RunFor(100 * time.Millisecond); err != nil {
			return
		}

		w.video.create = func(uint32, *uintptr) int32 {
			attempts++

			return -1
		}

		start := time.Now()

		w.SetCallbacks(rasm.WindowCallbacks{OnFrame: func(any, rasm.HostWindow) {
			frames++
			if frames < 4 {
				w.RequestFrame(true)

				return
			}

			w.Quit()
		}})
		w.RequestFrame(true)

		err = w.RunFor(2 * time.Second)
		elapsed = time.Since(start)
		idle = w.deadline(time.Time{})
	})

	require.NoError(t, err)
	require.Equal(t, 4, frames)
	require.Equal(t, 1, attempts)
	require.GreaterOrEqual(t, elapsed, 3*time.Millisecond)
	require.True(t, idle.IsZero())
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

	w.ctx.Tap = func(e rasm.Event) {
		if up, ok := e.(rasm.KeyReleaseEvent); ok && up.Keysym == "x" {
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
	var (
		err                  error
		retained, registered int
	)

	mainThread(func() {
		app := NewApplication()

		err = app.start()
		if err != nil {
			return
		}

		defer pool()()

		weak := send(class("NSHashTable"), "weakObjectsHashTable")
		ids := map[objc.ID]int{}

		for i := range 12 {
			drain := pool()
			ctx := rasm.NewContext(textfield.New("", "", textfield.Opt{}))

			var w *Window

			w, err = app.NewWindow("Lifecycle", ctx, 180, 80)
			if err != nil {
				ctx.Free()
				drain()

				return
			}

			send(weak, "addObject:", w.view)

			ids[w.view] = i
			w.Show()

			err = w.RenderNow()
			w.Pump()
			w.Free()

			w.Free()
			ctx.Free()
			send(class("CATransaction"), "flush")
			drain()

			if err != nil {
				return
			}
		}

		registered = len(app.windows)

		err = drainClosedViews(app, weak)

		retained = retainedViews(t, weak, ids)
	})
	require.NoError(t, err)
	require.Zero(t, registered, "registered windows after Free")
	require.Zero(t, retained, "AppKit content views retained after Free")
}

func retainedViews(t *testing.T, weak objc.ID, ids map[objc.ID]int) int {
	t.Helper()

	views := send(weak, "allObjects")

	retained := get[int](views, "count")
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

	return retained
}

func drainClosedViews(app *Application, weak objc.ID) error {
	if err := app.start(); err != nil {
		return err
	}

	defer app.Close()

	end := time.Now().Add(2 * time.Second)

	for {
		drain := pool()
		count := get[int](send(weak, "allObjects"), "count")

		drain()

		if count == 0 || time.Now().After(end) {
			return nil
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
	var (
		err    error
		sizes  [][2]int
		scales []float32
	)

	mainThread(func() {
		ctx := rasm.NewContext(textfield.New("", "Retina", textfield.Opt{}))
		defer ctx.Free()

		var w *Window

		w, err = NewWindow("Scale", ctx, 240, 120)
		if err != nil {
			return
		}
		defer w.Free()
		defer pool()()

		w.Show()

		if err = w.RunFor(100 * time.Millisecond); err != nil {
			return
		}

		bounds := get[rect](w.view, "bounds")
		for _, scale := range []float64{1, 2, 1} {
			w.updateBacking(bounds, scale)

			if err = w.RenderNow(); err != nil {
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

	var (
		err                                                                          error
		opened, presented, resized, moved, vetoed, closed, restored, fired, canceled bool
		reported                                                                     []error
		composed, committed, replaced                                                bool
	)

	onMain <- func() {
		defer close(done)

		input := textfield.New("", "", textfield.Opt{})
		ctx := rasm.NewContext(input)

		defer ctx.Free()

		ctx.OnRenderError = func(err error) { reported = append(reported, err) }

		prev := ctx.Host

		var w *Window

		w, err = NewWindow("AppKit smoke", ctx, 240, 160)
		if err != nil {
			return
		}

		defer pool()()
		defer w.Free()

		w.Show()

		if err = w.RunFor(100 * time.Millisecond); err != nil {
			return
		}

		opened = w.IsOpen() && w.Handle() != 0 && get[bool](w.id, "isVisible")
		presented = w.Frames() > 0 && w.RendererName() == mode

		if mode == selection.Metal {
			presented = presented && w.raster.SinkAttached() && send(w.metalLayer, "superlayer") == w.layer
		} else {
			presented = presented && send(w.layer, "contents") != 0
		}

		w.SetSize(320, 200)
		w.After(0, func() { canceled = true }).Stop()
		w.After(time.Millisecond, func() { fired = true })

		if err = w.RunFor(100 * time.Millisecond); err != nil {
			return
		}

		resized = w.raster.Width() == int(320*w.scale) && w.raster.Height() == int(200*w.scale)
		resized = resized && w.RendererName() == mode

		e := send(class("NSEvent"), "mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			5, point{12, 20}, 0, 0.0, int(w.Handle()), 0, 1, 0, float32(0))
		send(w.view, "mouseMoved:", e)

		moved = ctx.PointerX == int(12*w.scale) && ctx.PointerY == int(180*w.scale)-1
		ctx.FocusNode(input)

		send(w.view, "setMarkedText:selectedRange:replacementRange:", str("にほ"), textRange{Location: 2}, textRange{})

		composed = ctx.IME.Composing() && get[textRange](w.view, "markedRange").Length == 2
		send(w.view, "insertText:replacementRange:", str("日本"), textRange{})

		committed = !ctx.IME.Composing() && input.Edit != nil && input.Edit.Text == "日本"
		if _, err = ctx.Render(w.raster, w.width, w.height, true); err != nil {
			return
		}

		caret := get[rect](w.view, "firstRectForCharacterRange:actualRange:", textRange{}, 0)
		send(w.view, "insertText:replacementRange:", str("語"), textRange{1, 1})

		replaced = committed && caret.H > 0 && input.Edit.Text == "日語" && get[textRange](w.view, "selectedRange").Location == 2
		w.SetCallbacks(rasm.WindowCallbacks{OnClose: func(any, rasm.HostWindow) bool { return false }})
		send(w.id, "performClose:", 0)

		vetoed = w.IsOpen()

		w.SetCallbacks(rasm.WindowCallbacks{})
		send(w.id, "performClose:", 0)

		closed = !w.IsOpen()
		w.Free()

		restored = ctx.Host == prev
	}

	<-done
	require.NoError(t, err)
	require.Empty(t, reported)
	t.Run("presentation", func(t *testing.T) {
		require.True(t, opened, "visible window")
		require.True(t, presented, "layer image")
		require.True(t, resized, "resized framebuffer")
	})
	t.Run("input", func(t *testing.T) {
		require.True(t, moved, "native mouse event")
		require.True(t, composed, "marked text")
		require.True(t, committed, "committed text")
		require.True(t, replaced, "IME caret and replacement range")
	})
	t.Run("lifecycle", func(t *testing.T) {
		require.True(t, vetoed, "close veto")
		require.True(t, closed, "native close")
		require.True(t, restored, "previous host")
		require.True(t, fired, "timer")
		require.False(t, canceled, "stopped timer")
	})
}
