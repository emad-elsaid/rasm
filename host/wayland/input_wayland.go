//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"github.com/rajveermalviya/go-wayland/wayland/client"
)

// -- clipboard --

// dataDevice is wl_data_device with server-created offers handled by id.
type dataDevice struct {
	client.BaseProxy

	h *hostState
}

const (
	evdevBtnLeft   = 0x110
	evdevBtnRight  = 0x111
	evdevBtnMiddle = 0x112
)

// XKB_MOD_NAME_* indices: Shift, Control and Mod1 (Alt) are fixed in XKB.
const (
	xkbModShift = 1 << 0
	xkbModCtrl  = 1 << 2
	xkbModAlt   = 1 << 3
)

func (d *dataDevice) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // data_offer(new_id)
		id := client.Uint32(data[0:])
		offer := &client.DataOffer{}
		offer.SetContext(d.Context())
		offer.SetID(id)

		d.h.offers[id] = offer
		offer.SetOfferHandler(func(e client.DataOfferOfferEvent) {
			d.h.post(func() { d.h.acceptMime(offer, e.MimeType) })
		})
		d.h.post(func() { d.h.attachOffer(offer) })

	case 1: // enter(serial, surface, x, y, id)
		serial := client.Uint32(data[0:])
		s := d.h.surfaceByID(client.Uint32(data[4:]))
		x, y := client.Fixed(data[8:]), client.Fixed(data[12:])
		offer := d.h.offers[client.Uint32(data[16:])]
		d.h.post(func() { d.h.dragEnter(d.h.findWindow(s), offer, serial, x, y) })

	case 2: // leave
		d.h.post(func() { d.h.dragLeave() })

	case 3: // motion(time, x, y)
		x, y := client.Fixed(data[4:]), client.Fixed(data[8:])

		d.h.post(func() { d.h.dragMotion(x, y) })

	case 4: // drop
		d.h.post(func() { d.h.dragDrop() })

	case 5: // selection(offer)
		id := client.Uint32(data[0:])

		var offer *client.DataOffer

		if id != 0 {
			offer = d.h.offers[id]
		}

		d.h.post(func() { d.h.selectOffer(offer) })
	}
}

// StartDrag is wl_data_device.start_drag.
func (d *dataDevice) StartDrag(source *client.DataSource, origin, icon *client.Surface, serial uint32) error {
	var src, ori, ic uint32

	if source != nil {
		src = source.ID()
	}

	if origin != nil {
		ori = origin.ID()
	}

	if icon != nil {
		ic = icon.ID()
	}

	return writeIDs(d, 0, src, ori, ic, serial)
}

// SetSelection is wl_data_device.set_selection.
func (d *dataDevice) SetSelection(source *client.DataSource, serial uint32) error {
	id := uint32(0)
	if source != nil {
		id = source.ID()
	}

	return writeIDs(d, 1, id, serial)
}
