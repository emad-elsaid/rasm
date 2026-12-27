//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestWindow_OnMouseLeave(t *testing.T) {
	doc := js.Global().Get("EventTarget").New()
	w := inputWindow(t, doc)
	move := js.Global().Get("Event").New("mousemove")
	move.Set("clientX", 3)
	move.Set("clientY", 4)
	move.Set("buttons", 0)
	doc.Call("dispatchEvent", move)
	w.dispatchEvents()
	require.Equal(t, 3, w.ctx.PointerX)

	leave := js.Global().Get("Event").New("mouseleave")
	leave.Set("buttons", 1)
	w.canvas.Call("dispatchEvent", leave)
	w.dispatchEvents()
	require.Equal(t, 3, w.ctx.PointerX)

	leave.Set("buttons", 0)
	w.canvas.Call("dispatchEvent", leave)
	w.dispatchEvents()
	require.Equal(t, offscreen, w.ctx.PointerX)
}

func TestWindow_OwnsInput(t *testing.T) {
	doc := js.Global().Get("EventTarget").New()
	w := inputWindow(t, doc)
	doc.Set("activeElement", js.Global().Get("EventTarget").New())

	root := js.ValueOf(map[string]any{"activeElement": w.canvas})
	getRoot := js.FuncOf(func(js.Value, []js.Value) any { return root })

	defer getRoot.Release()

	w.canvas.Set("getRootNode", getRoot)

	key := js.Global().Get("Event").New("keydown")
	key.Set("key", "a")
	key.Set("code", "KeyA")
	w.canvas.Call("dispatchEvent", key)
	w.dispatchEvents()
	require.Equal(t, "a", w.ctx.HeldKey())

	root.Set("activeElement", js.Null())
	require.False(t, w.ownsInput())
}

func TestWindow_OnWheel(t *testing.T) {
	doc := js.Global().Get("EventTarget").New()
	first, second := inputWindow(t, doc), inputWindow(t, doc)
	doc.Set("activeElement", first.canvas)
	first.setDragging(true)

	key := js.Global().Get("Event").New("keydown")
	key.Set("key", "a")
	key.Set("code", "KeyA")
	first.canvas.Call("dispatchEvent", key)
	require.NotNil(t, first.queue)

	first.postEvent(inputEvent{kind: evTouch, id: 1, phase: input.TouchDown})

	wheel := js.Global().Get("Event").New("wheel", map[string]any{"cancelable": true})
	wheel.Set("deltaMode", 0)
	wheel.Set("deltaX", 0)
	wheel.Set("deltaY", 10)
	wheel.Set("clientX", 1)
	wheel.Set("clientY", 1)
	second.canvas.Call("dispatchEvent", wheel)

	require.True(t, wheel.Get("defaultPrevented").Bool())
	require.False(t, first.dragging())
	require.True(t, second.ownsInput())
	first.dispatchEvents()
	require.Empty(t, first.ctx.HeldKey())
	require.Zero(t, first.ctx.Touch(1, input.TouchUp, 0, 0, time.Second, 0))

	paste := js.Global().Get("Event").New("paste", map[string]any{"cancelable": true})
	first.canvas.Call("dispatchEvent", paste)
	require.False(t, paste.Get("defaultPrevented").Bool())
	second.canvas.Call("dispatchEvent", paste)
	require.True(t, paste.Get("defaultPrevented").Bool())

	second.canvas.Call("dispatchEvent", key)
	require.Equal(t, evWheel, second.queue.evs[0].kind)
	second.dispatchEvents()
	require.Equal(t, "a", second.ctx.HeldKey())
	second.Close()
	require.Empty(t, second.ctx.HeldKey())
	second.canvas.Call("dispatchEvent", key)
	require.Nil(t, second.queue)
}

func inputWindow(t *testing.T, doc js.Value) *Window {
	t.Helper()

	canvas := js.Global().Get("EventTarget").New()
	w := &Window{doc: doc, win: doc, canvas: canvas, ctx: rasm.NewContext(nil), frameScheduled: true}
	focus := js.FuncOf(func(js.Value, []js.Value) any {
		old := doc.Get("activeElement")
		doc.Set("activeElement", canvas)
		old.Call("dispatchEvent", js.Global().Get("Event").New("blur"))

		return nil
	})
	rect := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"left": 0, "top": 0, "width": 8, "height": 8}
	})

	canvas.Set("focus", focus)
	canvas.Set("getBoundingClientRect", rect)
	canvas.Set("width", 8)
	canvas.Set("height", 8)

	w.attach()
	t.Cleanup(func() {
		w.Free()
		w.ctx.Free()
		rect.Release()
		focus.Release()
	})

	return w
}

func TestWindow_OnContextLost(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	w := &Window{
		ctx: ctx, raster: gpu.NewRaster(8, 8), scale: dpr(),
		gpuBack: &webgl.Backend{}, frameScheduled: true,
	}
	old := js.Global().Get("document")

	defer js.Global().Set("document", old)

	js.Global().Set("document", js.Undefined())

	w.onContextLost(js.Value{}, nil)

	err := w.RunFor(time.Second)
	require.ErrorContains(t, err, "context lost")
	require.ErrorContains(t, err, "cannot replace")
	require.False(t, w.GPU())
}
