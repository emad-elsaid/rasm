//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later
// Canvas sizing, ImageData presentation, cursor and clipboard services.

package wasm

import (
	"strconv"
	"syscall/js"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// measure re-fits the canvas backing store to its CSS layout times the DPR.
func (w *Window) measure(width, height int) {
	if w.isClosed() {
		return
	}
	canvas := w.canvas
	cw, ch := w.layoutSize()
	if cw < 1 || ch < 1 {
		if width < 1 || height < 1 {
			return // no layout yet: keep the size it had
		}
		cw, ch = float64(max(1, width)), float64(max(1, height))
		if !w.injected { // the page owns an injected canvas's CSS size
			style := canvas.Get("style")
			style.Set("width", strconv.Itoa(int(cw))+"px")
			style.Set("height", strconv.Itoa(int(ch))+"px")
		}
	}
	scale := dpr()
	bw := max(1, int(cw*float64(scale)+0.5))
	bh := max(1, int(ch*float64(scale)+0.5))
	w.mu.Lock()
	changed := bw != w.w || bh != w.h || scale != w.scale
	w.w, w.h = bw, bh
	w.scale = scale
	if changed {
		w.renderPending, w.full = true, true
	}
	w.mu.Unlock()
	if !changed && w.raster != nil {
		return
	}
	kit.SetScale(scale)
	canvas.Set("width", bw)
	canvas.Set("height", bh)
	w.dropImage()
	if w.raster != nil {
		w.request()
	}
}

// layoutSize is the canvas's laid out CSS size; 0 when it has none.
func (w *Window) layoutSize() (float64, float64) {
	rect := w.canvas.Call("getBoundingClientRect")
	return rect.Get("width").Float(), rect.Get("height").Float()
}

// point is a client event position in canvas device pixels.
func (w *Window) point(e js.Value) (int, int) {
	rect := w.canvas.Call("getBoundingClientRect")
	return canvasXY(e.Get("clientX").Float(), e.Get("clientY").Float(),
		rect.Get("left").Float(), rect.Get("top").Float(),
		rect.Get("width").Float(), rect.Get("height").Float(),
		w.canvas.Get("width").Int(), w.canvas.Get("height").Int())
}

// Present is gpu_raster.c's copy to the window: damaged rects only.
func (w *Window) Present(_ []kit.Rect, r *gpu.Raster) {
	if w.gpuBack != nil {
		return // WebGL drew the frame from the sink
	}
	if r == nil {
		r = w.raster
	}
	if r == nil || w.isClosed() {
		return
	}
	rw, rh := r.Width(), r.Height()
	if rw < 1 || rh < 1 {
		return
	}
	data, fresh := w.ensureImage(rw, rh)
	rects := r.Damage()
	if fresh {
		rects = [][4]int{{0, 0, rw, rh}}
	}
	if len(rects) == 0 {
		return
	}
	pix := r.Pixels()
	alpha := r.Alpha()
	for _, rc := range rects {
		x0, y0 := max(0, rc[0]), max(0, rc[1])
		x1, y1 := min(rw, rc[0]+rc[2]), min(rh, rc[1]+rc[3])
		if x1 <= x0 || y1 <= y0 {
			continue
		}
		w.upload(data, x0, y0, x1-x0, y1-y0, pix, rw, alpha)
	}
}

// ensureImage keeps one canvas-sized ImageData; fresh means it was made now.
func (w *Window) ensureImage(rw, rh int) (js.Value, bool) {
	if w.imgW == rw && w.imgH == rh && w.img.Truthy() {
		return w.img.Get("data"), false
	}
	w.img = w.g2d.Call("createImageData", rw, rh)
	w.imgW, w.imgH = rw, rh
	return w.img.Get("data"), true
}

// dropImage forgets the backing ImageData after the canvas lost its pixels.
func (w *Window) dropImage() {
	w.img = js.Value{}
	w.imgW, w.imgH = 0, 0
}

// upload copies one rect into the ImageData and paints just that rect.
func (w *Window) upload(data js.Value, x, y, rw, rh int, pix []uint32, stride int, alpha bool) {
	n := rw * rh * 4
	if cap(w.scratch) < n {
		w.scratch = make([]byte, n)
	}
	buf := w.scratch[:n]
	rgbaRect(pix, stride, x, y, rw, rh, buf, alpha)
	view := w.scratchJS(n)
	js.CopyBytesToJS(view, buf)
	rowBytes := rw * 4
	for row, off := range imageRowOffsets(x, y, rw, rh, w.imgW) {
		rowView := view.Call("subarray", row*rowBytes, (row+1)*rowBytes)
		data.Call("set", rowView, off)
	}
	w.g2d.Call("putImageData", w.img, 0, 0, x, y, rw, rh)
}

// scratchJS is a Uint8Array view to copy a rect through (ImageData's own
// array is clamped and syscall/js only copies into plain Uint8Array).
func (w *Window) scratchJS(n int) js.Value {
	if w.u8.IsUndefined() || w.u8.Length() < n {
		w.u8 = js.Global().Get("Uint8Array").New(n)
	}
	return w.u8.Call("subarray", 0, n)
}

// applyCursor is the pointer shape, as the CSS cursor.
func (w *Window) applyCursor(cursor int) {
	cursor = kit.ClampI(cursor, 0, kit.CursorProgress)
	w.canvas.Get("style").Set("cursor", canvasCursor(cursor))
}

// setClip caches the text and writes the browser clipboard.
func (w *Window) setClip(text string) {
	w.mu.Lock()
	w.clipText, w.clipHave = text, true
	w.mu.Unlock()
	clip := js.Global().Get("navigator").Get("clipboard")
	if clip.Truthy() && clip.Get("writeText").Truthy() {
		p := clip.Call("writeText", text)
		if p.Truthy() {
			var settle js.Func
			settle = js.FuncOf(func(_ js.Value, args []js.Value) any {
				settle.Release()
				if len(args) > 0 && args[0].Type() == js.TypeObject {
					w.execCopy(text) // a refused write still leaves the text here
				}
				return nil
			})
			p.Call("then", settle, settle)
		}
		return
	}
	w.execCopy(text)
}

// readClipboard refreshes the cache; the read itself is async.
func (w *Window) readClipboard() {
	clip := js.Global().Get("navigator").Get("clipboard")
	if !clip.Truthy() || !clip.Get("readText").Truthy() {
		return
	}
	p := clip.Call("readText")
	if !p.Truthy() {
		return
	}
	var settle js.Func
	settle = js.FuncOf(func(_ js.Value, args []js.Value) any {
		settle.Release() // resolve or reject, the cache stays as it was
		if len(args) > 0 && args[0].Type() == js.TypeString {
			w.mu.Lock()
			w.clipText, w.clipHave = clipIn(args[0].String()), true
			w.mu.Unlock()
		}
		return nil
	})
	p.Call("then", settle, settle)
}

// execCopy is the fallback when navigator.clipboard is unavailable.
func (w *Window) execCopy(text string) {
	doc := w.doc
	body := doc.Get("body")
	if !body.Truthy() {
		return
	}
	ta := doc.Call("createElement", "textarea")
	ta.Set("value", text)
	style := ta.Get("style")
	style.Set("position", "fixed")
	style.Set("left", "-10000px")
	body.Call("appendChild", ta)
	ta.Call("select")
	doc.Call("execCommand", "copy")
	ta.Call("remove")
}
