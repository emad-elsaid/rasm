//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// zwp_primary_selection_v1: a selection channel of its own, separate from
// the wl_data_device clipboard. Middle click pastes it into a text focus.

package wayland

import (
	"github.com/emad-elsaid/rasm"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	primary "github.com/rajveermalviya/go-wayland/wayland/unstable/primary-selection-v1"
)

// primaryDevice is the seat's primary selection device; offers are
// server-created, so their ids are registered by hand.
type primaryDevice struct {
	wl.BaseProxy
	h *hostState
}

// primaryOffer is one server-created wp_primary_selection_offer.
type primaryOffer struct {
	wl.BaseProxy
	h    *hostState
	dead bool
}

func (o *primaryOffer) Dispatch(opcode uint32, fd int, data []byte) {
	if opcode == 0 { // offer(mime_type)
		mime := wl.String(data[4:]) // the string is padded, the client trims

		o.h.post(func() { o.h.primaryAcceptMime(o, mime) })
	}
}

// Destroy is wp_primary_selection_offer.destroy (opcode 1).
func (o *primaryOffer) Destroy() error {
	defer o.Context().Unregister(o)

	return writeIDs(o, 1)
}

// discard drops the proxy; a zero id is a test stand-in, not a wire object.
func (o *primaryOffer) discard() {
	if o != nil && o.ID() != 0 && !o.dead {
		o.dead = true
		_ = o.Destroy()
	}
}

// SetSelection is wp_primary_selection_device.set_selection (opcode 0).
func (d *primaryDevice) SetSelection(source *primary.PrimarySelectionSource, serial uint32) error {
	id := uint32(0)
	if source != nil {
		id = source.ID()
	}

	return writeIDs(d, 0, id, serial)
}

func (d *primaryDevice) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // data_offer(new_id)
		id := wl.Uint32(data[0:])
		o := &primaryOffer{h: d.h}
		o.SetContext(d.Context())
		o.SetID(id)

		if d.h.primaryOffers == nil {
			d.h.primaryOffers = map[uint32]*primaryOffer{}
		}

		d.h.primaryOffers[id] = o
		d.h.post(func() { d.h.primaryAttachOffer(o) })

	case 1: // selection(offer)
		id := wl.Uint32(data[0:])

		var o *primaryOffer

		if id != 0 {
			o = d.h.primaryOffers[id]
		}

		d.h.post(func() { d.h.primarySelectOffer(o) })
	}
}

// setupPrimary creates the manager's per-seat device after the globals.
func (h *hostState) setupPrimary() {
	if h.primaryManager == nil || h.seat == nil || h.primaryDevice != nil {
		return
	}

	d := &primaryDevice{h: h}
	d.SetContext(h.display.Context())
	h.display.Context().Register(d)

	if err := writeIDs(h.primaryManager, 1, d.ID(), h.seat.ID()); err != nil { // get_device
		debugLog("primary selection: %v", err)

		return
	}

	h.primaryDevice = d
	if h.primaryOffers == nil {
		h.primaryOffers = map[uint32]*primaryOffer{}
	}
}

// primaryAttachOffer tracks a new offer until its selection event.
func (h *hostState) primaryAttachOffer(o *primaryOffer) {
	if h.primaryPending != nil && h.primaryPending != o {
		h.primaryPending.discard()
	}

	h.primaryPending = o
	h.primaryMime = ""
}

// primaryAcceptMime is the offer's offer event: the first text mime wins.
func (h *hostState) primaryAcceptMime(o *primaryOffer, mime string) {
	if o != h.primaryPending || h.primaryMime != "" {
		return
	}

	switch mime {
	case "text/plain;charset=utf-8", "UTF8_STRING", "text/plain":
		h.primaryMime = mime
	}
}

// primarySelectOffer is the device's selection event.
func (h *hostState) primarySelectOffer(o *primaryOffer) {
	if h.primaryOffer != nil && h.primaryOffer != o {
		h.primaryOffer.discard()
	}

	h.primaryOffer = o
	if o == nil {
		h.primaryPending = nil
		h.primaryMime = ""
	}
}

// primaryGet reads the current primary selection, or our own copy.
func (h *hostState) primaryGet(win *Window) (string, bool) {
	h.clipMu.Lock()

	own := h.primarySource != nil
	text := h.primaryText
	h.clipMu.Unlock()

	if own {
		return win.localOfferText(text)
	}

	return win.readOfferText(h.primaryOffer, 0, h.primaryMime)
}

// primarySet offers text as the primary selection; copying also sets it, as
// the toolkit reports selection changes only through its clipboard calls.
func (h *hostState) primarySet(text string) {
	if h.primaryManager == nil || h.primaryDevice == nil {
		return
	}

	h.clipMu.Lock()

	h.primaryText = text
	h.clipMu.Unlock()

	src, err := h.primaryManager.CreateSource()
	if err != nil {
		return
	}

	src.SetSendHandler(h.primarySendHandler)
	src.SetCancelledHandler(func(primary.PrimarySelectionSourceCancelledEvent) {
		h.post(func() {
			if h.primarySource == src {
				h.primarySource = nil
			}

			_ = src.Destroy()
		})
	})

	_ = writeArgs(src, "text/plain;charset=utf-8") // offer
	_ = writeArgs(src, "UTF8_STRING")              // offer
	_ = writeArgs(src, "text/plain")               // offer
	_ = h.primaryDevice.SetSelection(src, h.lastSerial())

	if h.primarySource != nil {
		_ = h.primarySource.Destroy()
	}

	h.primarySource = src
}

// primarySendHandler answers a primary-selection send without blocking dispatch.
func (h *hostState) primarySendHandler(e primary.PrimarySelectionSourceSendEvent) {
	h.clipMu.Lock()

	data := h.primaryText
	h.clipMu.Unlock()
	sendAsync(e.Fd, data)
}

// primaryPaste inserts the primary selection at the text focus on a middle
// click inside it. Wayland has no middle-click convention of its own, so
// this is the primary selection's only reader.
func (h *hostState) primaryPaste(win *Window, x, y int) {
	if win == nil {
		return
	}

	ctx := win.ctx
	f := ctx.Focus

	if f == nil || !ctx.ImeTextFocus() {
		return
	}

	if under := ctx.HitAt(x, y); under == nil || (under != f && !under.IsWithin(f)) {
		return
	}

	if text, ok := h.primaryGet(win); ok && text != "" {
		ctx.Key(text, "", h.modsNow()&^rasm.Button1)
	}
}
