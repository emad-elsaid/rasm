//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Hand-written zwp_linux_dmabuf_v1 / zwp_linux_buffer_params_v1 bindings:
// the pinned client ships no linux-dmabuf protocol. Wire format follows
// linux-dmabuf-v1 (version 4). Create goes through create_immed, so a bad
// buffer comes back as a display error (setErr), never as a hang.

package wayland

import (
	"errors"
	"math"
	"sync"

	"github.com/rajveermalviya/go-wayland/wayland/client"
)

const (
	drmFormatARGB8888 uint32 = 0x34325241
	drmFormatXRGB8888 uint32 = 0x34325258
	drmModLinear      uint64 = 0
	drmModInvalid     uint64 = 0x00ffffffffffffff
	dmabufMaxPlanes          = 4
)

// dmabufFormat is one fourcc and the modifiers the compositor imports for it.
type dmabufFormat struct {
	Fourcc    uint32
	Modifiers []uint64
}

// dmabufPlane is one plane of a dmabuf; the caller keeps ownership of FD.
type dmabufPlane struct {
	FD             int
	Offset, Stride uint32
}

// dmabufGlobal is zwp_linux_dmabuf_v1; v3 modifier events arrive here.
type dmabufGlobal struct {
	client.BaseProxy
	version  uint32
	mu       sync.Mutex
	formats  []dmabufFormat
	feedback *dmabufFeedback
}

// dmabufParams is zwp_linux_buffer_params_v1.
type dmabufParams struct {
	probe *dmabufSet
	client.BaseProxy
	h    *hostState
	done func(*client.Buffer, bool) // async create result; nil for create_immed
}

func (d *dmabufGlobal) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // format(format)
		if len(data) < 4 {
			return
		}

		f := client.Uint32(data[0:])

		d.mu.Lock()

		if d.version >= 3 {
			d.formats = addDmabufFormat(d.formats, f)
		} else {
			d.formats = addDmabufFormat(d.formats, f, drmModInvalid)
		}

		d.mu.Unlock()

	case 1: // modifier(format, modifier_hi, modifier_lo)
		if len(data) < 12 {
			return
		}

		mod := uint64(client.Uint32(data[4:]))<<32 | uint64(client.Uint32(data[8:]))

		d.mu.Lock()

		d.formats = addDmabufFormat(d.formats, client.Uint32(data[0:]), mod)
		d.mu.Unlock()
	}
}

func (p *dmabufParams) Dispatch(opcode uint32, fd int, data []byte) {
	if p.done == nil {
		if opcode == 1 { // failed
			p.h.setErr(errors.New("wayland: linux-dmabuf buffer creation failed"))
		}

		return
	}

	done := p.done

	p.done = nil

	var buf *client.Buffer

	switch opcode {
	case 0: // created(new_id): a server-allocated wl_buffer routed by id
		if len(data) < 4 {
			return
		}

		buf = &client.Buffer{}
		buf.SetContext(p.Context())
		buf.SetID(client.Uint32(data))

		if p.h.srvBufs == nil {
			p.h.srvBufs = map[uint32]*client.Buffer{}
		}

		p.h.srvBufs[buf.ID()] = buf
	case 1: // failed
	default:
		p.done = done

		return
	}

	if ctx := p.Context(); ctx != nil {
		_ = writeIDs(p, 0) // destroy
		ctx.Unregister(p)
	}

	done(buf, buf != nil)
}

// addDmabufFormat adds fourcc and mods in first-seen order without duplicates.
func addDmabufFormat(list []dmabufFormat, fourcc uint32, mods ...uint64) []dmabufFormat {
	i := 0
	for i < len(list) && list[i].Fourcc != fourcc {
		i++
	}

	if i == len(list) {
		list = append(list, dmabufFormat{Fourcc: fourcc})
	}

	for _, m := range mods {
		have := false
		for _, x := range list[i].Modifiers {
			have = have || x == m
		}

		if !have {
			list[i].Modifiers = append(list[i].Modifiers, m)
		}
	}

	return list
}

// renderableDmabuf keeps the two formats the presenter draws in.
func renderableDmabuf(in []dmabufFormat) []dmabufFormat {
	var out []dmabufFormat

	for _, f := range in {
		if f.Fourcc == drmFormatARGB8888 || f.Fourcc == drmFormatXRGB8888 {
			out = append(out, dmabufFormat{f.Fourcc, append([]uint64(nil), f.Modifiers...)})
		}
	}

	return out
}

func encodeDmabufCreateParams(dmabufID, paramsID uint32) []byte {
	return encode(dmabufID, 1, paramsID)
}

func encodeDmabufAdd(paramsID, plane uint32, p dmabufPlane, modifier uint64) []byte {
	return encode(paramsID, 1, plane, p.Offset, p.Stride, uint32(modifier>>32), uint32(modifier&math.MaxUint32))
}

func encodeDmabufCreate(paramsID uint32, w, h int, fourcc, flags uint32) []byte {
	return encode(paramsID, 2, coordinate(w), coordinate(h), fourcc, flags)
}

func encodeDmabufCreateImmed(paramsID, bufferID uint32, w, h int, fourcc, flags uint32) []byte {
	return encode(paramsID, 3, bufferID, coordinate(w), coordinate(h), fourcc, flags)
}
