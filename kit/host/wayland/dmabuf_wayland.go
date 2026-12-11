//go:build linux && !js

// Hand-written zwp_linux_dmabuf_v1 / zwp_linux_buffer_params_v1 bindings:
// the pinned client ships no linux-dmabuf protocol. Wire format follows
// linux-dmabuf-v1 (version 4). Create goes through create_immed, so a bad
// buffer comes back as a display error (setErr), never as a hang.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"errors"
	"fmt"
	"sync"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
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
	wl.BaseProxy
	h        *hostState
	version  uint32
	mu       sync.Mutex
	formats  []dmabufFormat
	feedback *dmabufFeedback
}

// dmabufParams is zwp_linux_buffer_params_v1.
type dmabufParams struct {
	wl.BaseProxy
	h    *hostState
	done func(*wl.Buffer, bool) // async create result; nil for create_immed
}

func (d *dmabufGlobal) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // format(format)
		if len(data) < 4 {
			return
		}
		f := wl.Uint32(data[0:])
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
		mod := uint64(wl.Uint32(data[4:]))<<32 | uint64(wl.Uint32(data[8:]))
		d.mu.Lock()
		d.formats = addDmabufFormat(d.formats, wl.Uint32(data[0:]), mod)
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
	var buf *wl.Buffer
	switch opcode {
	case 0: // created(new_id): a server-allocated wl_buffer routed by id
		if len(data) < 4 {
			return
		}
		buf = &wl.Buffer{}
		buf.SetContext(p.Context())
		buf.SetID(wl.Uint32(data))
		if p.h.srvBufs == nil {
			p.h.srvBufs = map[uint32]*wl.Buffer{}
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

// setupDmabuf binds zwp_linux_dmabuf_v1 (v2+) and asks v4 for default feedback.
func (h *hostState) setupDmabuf(bind func(wl.Proxy, string, uint32), version uint32) {
	if version < 2 {
		return
	}
	d := &dmabufGlobal{h: h, version: min(version, 4)}
	h.display.Context().Register(d)
	bind(d, "zwp_linux_dmabuf_v1", d.version)
	h.dmabuf = d
	if d.version >= 4 {
		fb := newDmabufFeedback(h)
		h.display.Context().Register(fb)
		if err := writeIDs(d, 2, fb.ID()); err != nil { // get_default_feedback
			debugLog("dmabuf feedback: %v", err)
			h.display.Context().Unregister(fb)
			return
		}
		d.feedback = fb
	}
}

// dmabufFormats lists ARGB8888/XRGB8888 and their modifiers, preferred first.
func (h *hostState) dmabufFormats() []dmabufFormat {
	d := h.dmabuf
	if d == nil {
		return nil
	}
	if d.feedback != nil {
		if f, ok := d.feedback.formats(); ok {
			return renderableDmabuf(f)
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return renderableDmabuf(d.formats)
}

// dmabufMainDevice is the compositor's main dev_t (v4 feedback only).
func (h *hostState) dmabufMainDevice() (uint64, bool) {
	if h.dmabuf == nil || h.dmabuf.feedback == nil {
		return 0, false
	}
	return h.dmabuf.feedback.mainDevice()
}

// getSurfaceFeedback is zwp_linux_dmabuf_v1.get_surface_feedback (v4).
func (d *dmabufGlobal) getSurfaceFeedback(surface *wl.Surface) (*dmabufFeedback, error) {
	if d.version < 4 {
		return nil, errors.New("wayland: linux-dmabuf feedback needs version 4")
	}
	fb := newDmabufFeedback(d.h)
	d.Context().Register(fb)
	if err := writeIDs(d, 3, fb.ID(), surface.ID()); err != nil {
		d.Context().Unregister(fb)
		return nil, err
	}
	return fb, nil
}

func encodeDmabufCreateParams(dmabufID, paramsID uint32) []byte {
	return encode(dmabufID, 1, paramsID)
}

func encodeDmabufAdd(paramsID, plane uint32, p dmabufPlane, modifier uint64) []byte {
	return encode(paramsID, 1, plane, p.Offset, p.Stride, uint32(modifier>>32), uint32(modifier))
}

func encodeDmabufCreate(paramsID uint32, w, h int, fourcc, flags uint32) []byte {
	return encode(paramsID, 2, uint32(w), uint32(h), fourcc, flags)
}

func encodeDmabufCreateImmed(paramsID, bufferID uint32, w, h int, fourcc, flags uint32) []byte {
	return encode(paramsID, 3, bufferID, uint32(w), uint32(h), fourcc, flags)
}

// dmabufCreate wraps dmabuf planes into a wl_buffer; the fds stay the caller's and the caller sets the release handler.
func (h *hostState) dmabufCreate(w, hgt int, fourcc uint32, modifier uint64, planes []dmabufPlane) (*wl.Buffer, error) {
	d := h.dmabuf
	switch {
	case d == nil:
		return nil, errors.New("wayland: no linux-dmabuf")
	case w <= 0 || hgt <= 0:
		return nil, fmt.Errorf("wayland: bad dmabuf size %dx%d", w, hgt)
	case len(planes) == 0 || len(planes) > dmabufMaxPlanes:
		return nil, fmt.Errorf("wayland: bad dmabuf plane count %d", len(planes))
	}
	ctx := d.Context()
	p := &dmabufParams{h: h}
	ctx.Register(p)
	defer func() {
		_ = writeIDs(p, 0) // destroy
		ctx.Unregister(p)
	}()
	if err := ctx.WriteMsg(encodeDmabufCreateParams(d.ID(), p.ID()), nil); err != nil {
		return nil, err
	}
	for i, pl := range planes {
		if err := ctx.WriteMsg(encodeDmabufAdd(p.ID(), uint32(i), pl, modifier), unix.UnixRights(pl.FD)); err != nil {
			return nil, err
		}
	}
	buf := wl.NewBuffer(ctx)
	if err := ctx.WriteMsg(encodeDmabufCreateImmed(p.ID(), buf.ID(), w, hgt, fourcc, 0), nil); err != nil {
		ctx.Unregister(buf)
		return nil, err
	}
	return buf, nil
}

// dmabufCreateAsync is the non-fatal create: done gets the wl_buffer on created, or false on failed. The fds stay the caller's.
func (h *hostState) dmabufCreateAsync(w, hgt int, fourcc uint32, modifier uint64, planes []dmabufPlane, done func(*wl.Buffer, bool)) error {
	d := h.dmabuf
	switch {
	case d == nil:
		return errors.New("wayland: no linux-dmabuf")
	case w <= 0 || hgt <= 0:
		return fmt.Errorf("wayland: bad dmabuf size %dx%d", w, hgt)
	case len(planes) == 0 || len(planes) > dmabufMaxPlanes:
		return fmt.Errorf("wayland: bad dmabuf plane count %d", len(planes))
	}
	if h.srvBufs == nil {
		h.srvBufs = map[uint32]*wl.Buffer{}
	}
	ctx := d.Context()
	p := &dmabufParams{h: h, done: done}
	ctx.Register(p)
	fail := func(err error) error {
		_ = writeIDs(p, 0)
		ctx.Unregister(p)
		return err
	}
	if err := ctx.WriteMsg(encodeDmabufCreateParams(d.ID(), p.ID()), nil); err != nil {
		ctx.Unregister(p)
		return err
	}
	for i, pl := range planes {
		if err := ctx.WriteMsg(encodeDmabufAdd(p.ID(), uint32(i), pl, modifier), unix.UnixRights(pl.FD)); err != nil {
			return fail(err)
		}
	}
	if err := ctx.WriteMsg(encodeDmabufCreate(p.ID(), w, hgt, fourcc, 0), nil); err != nil {
		return fail(err)
	}
	return nil
}

// dmabufBufDestroy destroys a server-created buffer and forgets its id.
func (h *hostState) dmabufBufDestroy(b *wl.Buffer) {
	if b == nil {
		return
	}
	delete(h.srvBufs, b.ID())
	if b.Context() != nil {
		_ = b.Destroy()
	}
}
