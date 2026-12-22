//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Drag and drop over wl_data_device, separate from the clipboard: a drag
// source (text and/or text/uri-list) via start_drag, and a destination
// driven by enter/motion/leave/drop.

package wayland

import (
	"net/url"
	"strings"

	"github.com/emad-elsaid/rasm"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
)

// DragPhase identifies a stage of a drag over a window.
type DragPhase = rasm.DragPhase

// DragEvent carries a host-neutral drag update.
type DragEvent = rasm.DragEvent

// Drag phases follow the Wayland data device events.
const (
	DragEnter  = rasm.DragEnter
	DragMotion = rasm.DragMotion
	DragLeave  = rasm.DragLeave
	DragDrop   = rasm.DragDrop
)

// dragState is the drag currently over one of our windows.
type dragState struct {
	win   *Window
	offer *wl.DataOffer
	mime  string
	x, y  float64
}

// dragMime picks what the destination asks for: URI lists first, then text.
func dragMime(mimes []string) string {
	for _, m := range mimes {
		if m == "text/uri-list" {
			return m
		}
	}

	for _, want := range []string{"text/plain;charset=utf-8", "UTF8_STRING", "text/plain"} {
		for _, m := range mimes {
			if m == want {
				return m
			}
		}
	}

	return ""
}

// parseURIList splits text/uri-list: CRLF lines, '#' comments skipped.
func parseURIList(s string) []string {
	var out []string

	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		out = append(out, line)
	}

	return out
}

// dragPayload is what the source sends for a mime type.
func (h *hostState) dragPayload(mime string) string {
	h.dragMu.Lock()
	defer h.dragMu.Unlock()

	if mime == "text/uri-list" {
		list := strings.Join(h.dragURIs, "\r\n")
		if list != "" {
			list += "\r\n"
		}

		return list
	}

	return h.dragText
}

// setDragSource records the source and its window under dragMu.
func (h *hostState) setDragSource(src *wl.DataSource, win *Window) {
	h.dragMu.Lock()

	h.dragSource, h.dragWin = src, win
	h.dragMu.Unlock()
}

// dragOrigin returns the source and its window under dragMu.
func (h *hostState) dragOrigin() (*wl.DataSource, *Window) {
	h.dragMu.Lock()
	defer h.dragMu.Unlock()

	return h.dragSource, h.dragWin
}

// clearDragSource forgets src if it is still the current drag source.
func (h *hostState) clearDragSource(src *wl.DataSource) {
	h.dragMu.Lock()

	if h.dragSource == src {
		h.dragSource, h.dragWin = nil, nil
	}

	h.dragMu.Unlock()
}

// DragStart is wl_data_device.start_drag for the window's surface: offers
// text and/or text/uri-list. The serial is the last input event's, as the
// protocol requires; without one the compositor refuses the drag.
func (w *Window) DragStart(text string, uris []string) bool {
	if w == nil || (text == "" && len(uris) == 0) {
		return false
	}

	h := w.host
	if h == nil || h.dataManager == nil || h.dataDevice == nil {
		return false
	}

	w.mu.Lock()

	open, surface := w.open, w.surface
	w.mu.Unlock()

	serial := h.lastSerial()
	if !open || surface == nil || serial == 0 {
		return false
	}

	src, err := h.dataManager.CreateDataSource()
	if err != nil {
		return false
	}

	h.offerDrag(src, text, uris)

	if err := h.dataDevice.StartDrag(src, surface, nil, serial); err != nil {
		_ = src.Destroy()

		return false
	}

	h.setDragSource(src, w)

	return true
}

func (h *hostState) offerDrag(src *wl.DataSource, text string, uris []string) {
	h.dragMu.Lock()

	h.dragText = text

	h.dragURIs = append([]string(nil), uris...)
	h.dragMu.Unlock()
	src.SetSendHandler(h.dragSendHandler)

	// data_source.set_actions: required for drag-and-drop, copy only
	if h.dataActions {
		_ = src.SetActions(uint32(wl.DataDeviceManagerDndActionCopy))
	}

	src.SetCancelledHandler(func(wl.DataSourceCancelledEvent) {
		h.post(func() {
			h.clearDragSource(src)

			_ = src.Destroy()
		})
	})
	src.SetDndFinishedHandler(func(wl.DataSourceDndFinishedEvent) {
		h.post(func() {
			h.clearDragSource(src)

			_ = src.Destroy()
		})
	})

	if len(uris) > 0 {
		_ = writeString(src, 0, "text/uri-list", -1) // offer
	}

	if text != "" {
		_ = writeString(src, 0, "text/plain;charset=utf-8", -1)
		_ = writeString(src, 0, "UTF8_STRING", -1)
		_ = writeString(src, 0, "text/plain", -1)
	}
}

// dragSendHandler answers a data_source.send without blocking dispatch.
func (h *hostState) dragSendHandler(e wl.DataSourceSendEvent) {
	sendAsync(e.Fd, h.dragPayload(e.MimeType))
}

// SetDragHandler installs the destination callback; nil clears it.
func (w *Window) SetDragHandler(fn func(DragEvent)) {
	w.mu.Lock()

	w.onDrag = fn
	w.mu.Unlock()
}

// dragEmit runs the destination callback on the loop.
func (w *Window) dragEmit(e DragEvent) {
	w.mu.Lock()

	fn := w.onDrag
	w.mu.Unlock()

	if fn != nil {
		fn(e)
	} else if e.Phase == DragDrop && len(e.URIs) != 0 {
		w.ctx.DropFiles(int(w.surfacePx(e.X)), int(w.surfacePx(e.Y)), localFiles(e.URIs))
	}
}

func localFiles(uris []string) []string {
	var paths []string

	for _, raw := range uris {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "file" || u.User != nil {
			continue
		}

		if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
			continue
		}

		if !strings.HasPrefix(u.Path, "/") || strings.ContainsRune(u.Path, 0) {
			continue
		}

		paths = append(paths, u.Path)
	}

	return paths
}

// dragEnter sets win as the drag target.
func (h *hostState) dragEnter(win *Window, offer *wl.DataOffer, serial uint32, x, y float64) {
	if win == nil || offer == nil {
		return
	}

	if old := h.drag; old != nil && old.offer != offer {
		h.drag = nil
		h.finishDragOffer(old.offer) // a missed leave: drop the stale offer
	}

	mime := dragMime(h.offerMimes[offer.ID()])
	if mime == "" {
		return // nothing we can take
	}

	if offer.Context() != nil {
		_ = writeArgs(offer, serial, mime) // accept

		if h.dataActions {
			action := uint32(wl.DataDeviceManagerDndActionCopy)

			_ = offer.SetActions(action, action)
		}
	}

	h.drag = &dragState{win: win, offer: offer, mime: mime, x: x, y: y}
	if h.pendingOffer == offer {
		h.pendingOffer = nil // a drag offer is not a clipboard selection
	}

	win.dragEmit(DragEvent{Phase: DragEnter, X: x, Y: y, Mime: mime})
}

func (h *hostState) dragMotion(x, y float64) {
	d := h.drag
	if d == nil {
		return
	}

	d.x, d.y = x, y
	d.win.dragEmit(DragEvent{Phase: DragMotion, X: x, Y: y, Mime: d.mime})
}

// dragDrop reads the payload and finishes the transfer.
func (h *hostState) dragDrop() {
	d := h.drag
	if d == nil {
		return
	}

	h.drag = nil

	var (
		text string
		ok   bool
	)

	if src, _ := h.dragOrigin(); src != nil {
		text, ok = d.win.localOfferText(h.dragPayload(d.mime))
	} else {
		text, ok = d.win.readOfferText(d.offer, 1, d.mime) // data_offer.receive
	}

	e := DragEvent{Phase: DragDrop, X: d.x, Y: d.y, Mime: d.mime, Text: text}
	if d.mime == "text/uri-list" {
		e.URIs = parseURIList(text)
	}

	if ok && h.dataActions && d.offer.Context() != nil {
		_ = d.offer.Finish()
	}

	h.finishDragOffer(d.offer)
	d.win.dragEmit(e)
}

// dragLeave handles both pointer exit and cancellation.
func (h *hostState) dragLeave() {
	d := h.drag
	if d == nil {
		return
	}

	h.drag = nil
	h.finishDragOffer(d.offer)
	d.win.dragEmit(DragEvent{Phase: DragLeave, X: d.x, Y: d.y, Mime: d.mime})
}

// finishDragOffer destroys a drag offer and forgets its mime types.
func (h *hostState) finishDragOffer(offer *wl.DataOffer) {
	h.forgetOffer(offer)
}
