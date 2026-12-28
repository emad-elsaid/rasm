//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// zwp_primary_selection_v1: a selection channel of its own, separate from
// the wl_data_device clipboard. Middle click pastes it into a text focus.

package wayland

import (
	"github.com/rajveermalviya/go-wayland/wayland/client"
	primary_selection "github.com/rajveermalviya/go-wayland/wayland/unstable/primary-selection-v1"
)

// primaryDevice is the seat's primary selection device; offers are
// server-created, so their ids are registered by hand.
type primaryDevice struct {
	client.BaseProxy

	h *hostState
}

// primaryOffer is one server-created wp_primary_selection_offer.
type primaryOffer struct {
	client.BaseProxy

	h    *hostState
	dead bool
}

func (o *primaryOffer) Dispatch(opcode uint32, fd int, data []byte) {
	if opcode == 0 { // offer(mime_type)
		mime := client.String(data[4:]) // the string is padded, the client trims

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
func (d *primaryDevice) SetSelection(source *primary_selection.PrimarySelectionSource, serial uint32) error {
	id := uint32(0)
	if source != nil {
		id = source.ID()
	}

	return writeIDs(d, 0, id, serial)
}

func (d *primaryDevice) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // data_offer(new_id)
		id := client.Uint32(data[0:])
		o := &primaryOffer{h: d.h}
		o.SetContext(d.Context())
		o.SetID(id)

		if d.h.primaryOffers == nil {
			d.h.primaryOffers = map[uint32]*primaryOffer{}
		}

		d.h.primaryOffers[id] = o
		d.h.post(func() { d.h.primaryAttachOffer(o) })

	case 1: // selection(offer)
		id := client.Uint32(data[0:])

		var o *primaryOffer

		if id != 0 {
			o = d.h.primaryOffers[id]
		}

		d.h.post(func() { d.h.primarySelectOffer(o) })
	}
}
