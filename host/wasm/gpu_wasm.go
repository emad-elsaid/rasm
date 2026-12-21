//go:build js && wasm

// WebGL presentation for the browser host: attach the backend to the canvas,
// fall back to the ImageData path on any attach or context failure.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"errors"
	"fmt"
	"syscall/js"

	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/emad-elsaid/rasm/host/selection"
)

// RendererCandidates lists the browser renderers: WebGL, then software.
func RendererCandidates() []selection.RendererOption {
	return browserRenderers(webgl.Available())
}

func browserRenderers(webglAvailable bool) []selection.RendererOption {
	detail := ""

	if !webglAvailable {
		detail = "no WebGL context"
	}

	return []selection.RendererOption{
		{Name: selection.WebGL, Available: webglAvailable, Detail: detail},
		{Name: selection.Software, Available: true},
	}
}

// requestedRenderer reads the override or RASM_GPU; errors stay visible.
func requestedRenderer(name string) (string, error) {
	mode, err := selection.RendererRequest(name)
	if err != nil {
		return selection.Software, err
	}

	return mode, nil
}

// chooseRenderer attaches WebGL when the plan selects it; software is nil.
// The first error is the cause of an auto fallback; fatal ends window creation.
func chooseRenderer(canvas js.Value, mode string, modeErr error) (back *webgl.Backend, cause, fatal error) {
	if modeErr != nil {
		return nil, nil, modeErr
	}

	// Try the target directly: a probe context can evict another window's context.
	plan, explicit, err := selection.PlanRenderers(mode, selection.Browser, browserRenderers(true))
	if err != nil {
		return nil, nil, err
	}

	if len(plan) == 0 || plan[0].Name != selection.WebGL {
		return nil, nil, nil
	}

	back, err = webgl.NewFromElementWithConfig(
		canvas,
		webgl.Config{PreserveDrawingBuffer: true},
	) // the host streams damaged regions only
	if err != nil {
		cause, fatal = attachOutcome(explicit, fmt.Errorf("webgl: %w", err))

		return nil, cause, fatal
	}

	return back, nil, nil
}

// replaceCanvas makes a fresh 2D canvas when a failed WebGL attempt locked
// the original one; both the DOM and the Window use the replacement.
func replaceCanvas(old js.Value) (js.Value, js.Value) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return old, js.Value{}
	}

	canvas := doc.Call("createElement", "canvas")
	if !canvas.Truthy() {
		return old, js.Value{}
	}

	g2d := canvas.Call("getContext", "2d")
	if !g2d.Truthy() {
		return old, js.Value{}
	}

	if id := old.Get("id"); id.Truthy() {
		canvas.Set("id", id)
	}

	if class := old.Get("className"); class.Truthy() {
		canvas.Set("className", class)
	}

	if w := old.Get("width"); w.Truthy() {
		canvas.Set("width", w)
	}

	if h := old.Get("height"); h.Truthy() {
		canvas.Set("height", h)
	}

	canvas.Set("tabIndex", old.Get("tabIndex"))

	if css := old.Get("style").Get("cssText"); css.Truthy() {
		canvas.Get("style").Set("cssText", css)
	}

	parent := old.Get("parentNode")
	if parent.Truthy() {
		parent.Call("replaceChild", canvas, old)
	} else if body := doc.Get("body"); body.Truthy() {
		body.Call("appendChild", canvas)
	} else {
		return old, js.Value{}
	}

	return canvas, g2d
}

// dropGPU releases the WebGL backend and returns the raster to software.
func (w *Window) dropGPU() {
	back := w.gpuBack
	if back == nil {
		return
	}

	w.gpuBack = nil
	if w.raster != nil {
		w.raster.DetachSink()
		w.raster.Invalidate()
	}

	back.Close()
}

// GPU reports whether a WebGL presenter is attached.
func (w *Window) GPU() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.gpuBack != nil
}

// RendererName is the attached renderer, or software.
func (w *Window) RendererName() string {
	if w.GPU() {
		return selection.WebGL
	}

	return selection.Software
}

// contextLost reports whether the attached WebGL context was evicted.
func (w *Window) contextLost() bool {
	back := w.gpuBack
	if back == nil {
		return false
	}

	lost := back.GL().Call("isContextLost")

	return lost.Type() == js.TypeBoolean && lost.Bool()
}

// fallbackSoftware swaps a lost WebGL canvas for a fresh 2D one and redraws.
func (w *Window) fallbackSoftware(cause error) error {
	if w.isClosed() || w.gpuBack == nil {
		return cause
	}

	w.dropGPU()

	old := w.canvas
	focused := w.ownsInput()
	canvas, g2d := replaceCanvas(old)

	if !g2d.Truthy() || canvas.Equal(old) {
		return errors.Join(cause, errors.New("wasm: cannot replace WebGL canvas with a 2d canvas"))
	}

	w.unbindCanvas()

	w.canvas, w.g2d = canvas, g2d
	w.dropImage()
	w.bindCanvas()

	if focused {
		w.takeInput()
	}

	w.requestFull()

	return cause
}
