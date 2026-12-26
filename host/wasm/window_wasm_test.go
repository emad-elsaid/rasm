//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"errors"
	"syscall/js"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/stretchr/testify/require"
)

func TestInjectedCanvas(t *testing.T) {
	global := js.Global()
	defer global.Set("__rasm_canvas", global.Get("__rasm_canvas"))

	get := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer get.Release()

	for range 2 {
		canvas := js.ValueOf(map[string]any{"getContext": get})
		if doc := global.Get("document"); doc.Truthy() {
			canvas = doc.Call("createElement", "canvas")
		}

		global.Set("__rasm_canvas", canvas)
		require.True(t, injectedCanvas().Equal(canvas))
	}

	global.Set("__rasm_canvas", js.Undefined())
	require.True(t, injectedCanvas().IsUndefined())
}

func TestWindowCanvas(t *testing.T) {
	t.Run("second window owns a separate canvas", func(t *testing.T) {
		doc := js.Global().Get("EventTarget").New()
		first := inputWindow(t, doc)
		first.canvas.Set("style", map[string]any{})

		create := js.FuncOf(func(js.Value, []js.Value) any {
			return map[string]any{"style": map[string]any{}}
		})
		defer create.Release()

		appendChild := js.FuncOf(func(js.Value, []js.Value) any { return nil })
		defer appendChild.Release()

		doc.Set("createElement", create)
		doc.Set("body", map[string]any{"appendChild": appendChild})

		second, created, err := windowCanvas(doc, first.canvas, "", 32, 32)
		require.NoError(t, err)
		require.True(t, created)
		require.False(t, first.canvas.Equal(second))

		first.Close()

		again, created, err := windowCanvas(doc, first.canvas, "", 32, 32)
		require.NoError(t, err)
		require.False(t, created)
		require.True(t, first.canvas.Equal(again))
	})

	get := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"style": map[string]any{}}
	})
	defer get.Release()

	doc := js.ValueOf(map[string]any{"getElementById": get})
	_, _, err := windowCanvas(doc, js.Undefined(), "not-a-canvas", 32, 32)
	require.ErrorContains(t, err, "not a canvas")
}

func TestWindow_Timer(t *testing.T) {
	w := inputWindow(t, js.Global().Get("EventTarget").New())

	w.nextTimer = 1

	fired := make(chan int, 2)

	w.SetCallbacks(rasm.WindowCallbacks{OnTimer: func(_ any, _ rasm.HostWindow, id int) {
		fired <- id
	}})

	w.CancelTimer(w.Timer(0))

	want := w.Timer(time.Millisecond)

	select {
	case id := <-fired:
		require.Equal(t, want, id)
	case <-time.After(time.Second):
		t.Fatal("secondary canvas timer waited for a frame")
	}
}

func TestWindow_RenderNow(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		loop, fail bool
	}{
		{"Manual", selection.Auto, false, false},
		{"Auto", selection.Auto, true, false},
		{"Explicit", selection.WebGL, true, false},
		{"UnavailableCanvas", selection.Auto, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := rasm.NewContext(nil)
			defer ctx.Free()

			cause := errors.New("submission failed")
			w := &Window{
				ctx: ctx, raster: gpu.NewRaster(8, 8), w: 8, h: 8, scale: dpr(),
				gpuBack: &webgl.Backend{}, autoGPU: tc.mode == selection.Auto,
				frame: make(chan struct{}, 1), frameScheduled: true,
				canvas: js.ValueOf(map[string]any{"style": map[string]any{}}),
			}
			w.raster.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return cause }})

			old := js.Global().Get("document")

			defer js.Global().Set("document", old)

			js.Global().Set("document", js.Undefined())

			if !tc.fail {
				stub := js.FuncOf(func(js.Value, []js.Value) any { return true })
				defer stub.Release()

				create := js.FuncOf(func(js.Value, []js.Value) any {
					return map[string]any{"getContext": stub, "addEventListener": stub}
				})

				defer create.Release()

				js.Global().
					Set("document", map[string]any{"createElement": create, "body": map[string]any{"appendChild": stub}})
			}

			var reported []error

			ctx.OnRenderError = func(err error) {
				reported = append(reported, err)

				w.Quit()
			}

			var err error

			if tc.loop {
				w.frame <- struct{}{}

				err = w.RunFor(time.Second)
			} else {
				err = w.RenderNow()
			}

			require.False(t, w.GPU())
			require.False(t, w.raster.SinkAttached())
			require.Zero(t, w.Frames())

			if !tc.fail {
				require.True(t, w.full && w.renderPending)
			}

			if tc.loop && !tc.fail && tc.mode == selection.Auto {
				require.NoError(t, err)
				require.Len(t, reported, 1)
				require.ErrorIs(t, reported[0], cause)

				return
			}

			require.Empty(t, reported)
			require.ErrorIs(t, err, cause)

			if tc.fail {
				require.ErrorContains(t, err, "cannot replace")
			}
		})
	}
}
