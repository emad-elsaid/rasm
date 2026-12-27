//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"syscall/js"

	"github.com/emad-elsaid/rasm/host/selection"
)

// RendererCandidates probes canvas renderers in preference order.
func RendererCandidates() []selection.RendererOption {
	return selection.Candidates(selection.Browser, "")
}

func canvasPlan(renderer string) ([]selection.RendererOption, bool, error) {
	mode, err := selection.RendererRequest(renderer)
	if err != nil {
		return nil, false, err
	}

	// Try the target directly: a probe context can evict another window's context.
	return selection.PlanRenderers(mode, selection.Browser, selection.Unprobed(selection.Browser))
}

// replaceCanvas replaces a locked canvas with a fresh 2D canvas.
func replaceCanvas(old js.Value) (replacement, context js.Value) {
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
