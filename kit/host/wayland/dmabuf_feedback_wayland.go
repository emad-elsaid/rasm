//go:build linux && !js

// zwp_linux_dmabuf_feedback_v1: the format table plus tranches, rebuilt on every done.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"encoding/binary"
	"sync"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

const dmabufMaxTable = 1 << 22

// dmabufTranche is one tranche_done group: target device, flags, formats.
type dmabufTranche struct {
	Device  uint64
	Flags   uint32
	Formats []dmabufFormat
}

type dmabufTableEntry struct {
	Fourcc   uint32
	Modifier uint64
}

type dmabufFeedback struct {
	wl.BaseProxy
	h        *hostState
	mu       sync.Mutex
	table    []dmabufTableEntry
	pending  dmabufTranche // the tranche being built
	pMain    uint64
	pTranche []dmabufTranche
	main     uint64
	tranches []dmabufTranche
	ready    bool
}

func newDmabufFeedback(h *hostState) *dmabufFeedback { return &dmabufFeedback{h: h} }

// eventArray is the payload of a wire array argument, nil when short.
func eventArray(data []byte) []byte {
	if len(data) < 4 {
		return nil
	}
	n := int(wl.Uint32(data))
	if n > len(data)-4 {
		return nil
	}
	return data[4 : 4+n]
}

// devT reads a native-endian dev_t of up to 8 bytes.
func devT(b []byte) uint64 {
	switch len(b) {
	case 8:
		return binary.NativeEndian.Uint64(b)
	case 4:
		return uint64(binary.NativeEndian.Uint32(b))
	}
	return 0
}

// readDmabufTable copies the format table out of fd, or nil when it is unusable.
func readDmabufTable(fd int, size uint32) []dmabufTableEntry {
	if size == 0 || size%16 != 0 || size > dmabufMaxTable {
		return nil
	}
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Size < int64(size) {
		return nil
	}
	m, err := unix.Mmap(fd, 0, int(size), unix.PROT_READ, unix.MAP_PRIVATE)
	if err != nil {
		return nil
	}
	defer func() { _ = unix.Munmap(m) }()
	t := make([]dmabufTableEntry, size/16)
	for i := range t {
		t[i] = dmabufTableEntry{
			Fourcc:   binary.NativeEndian.Uint32(m[i*16:]),
			Modifier: binary.NativeEndian.Uint64(m[i*16+8:]),
		}
	}
	return t
}

// takeFD claims the table fd, which can ride on an earlier message of its flush.
func (f *dmabufFeedback) takeFD(fd int) int {
	if f.h == nil {
		return fd
	}
	if fd < 0 {
		fd = f.h.pendingFD
	}
	f.h.pendingFD = -1
	return fd
}

func (f *dmabufFeedback) Dispatch(opcode uint32, fd int, data []byte) {
	if opcode == 1 {
		fd = f.takeFD(fd)
		defer func() {
			if fd >= 0 {
				_ = unix.Close(fd)
			}
		}()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch opcode {
	case 0: // done: commit the rebuilt state
		f.main, f.tranches, f.ready = f.pMain, f.pTranche, true
		f.pMain, f.pTranche, f.pending = 0, nil, dmabufTranche{}
	case 1: // format_table(fd, size)
		if fd >= 0 && len(data) >= 4 {
			f.table = readDmabufTable(fd, wl.Uint32(data))
		}
	case 2: // main_device(array)
		f.pMain = devT(eventArray(data))
	case 3: // tranche_done
		f.pTranche = append(f.pTranche, f.pending)
		f.pending = dmabufTranche{}
	case 4: // tranche_target_device(array)
		f.pending.Device = devT(eventArray(data))
	case 5: // tranche_formats(array of u16 table indices)
		a := eventArray(data)
		for i := 0; i+2 <= len(a); i += 2 {
			if idx := int(binary.NativeEndian.Uint16(a[i:])); idx < len(f.table) {
				e := f.table[idx]
				f.pending.Formats = addDmabufFormat(f.pending.Formats, e.Fourcc, e.Modifier)
			}
		}
	case 6: // tranche_flags(flags)
		if len(data) >= 4 {
			f.pending.Flags = wl.Uint32(data)
		}
	}
}

// formats is the union of all tranches in tranche order; false before the first done.
func (f *dmabufFeedback) formats() ([]dmabufFormat, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []dmabufFormat
	for _, t := range f.tranches {
		for _, fm := range t.Formats {
			out = addDmabufFormat(out, fm.Fourcc, fm.Modifiers...)
		}
	}
	return out, f.ready
}

func (f *dmabufFeedback) mainDevice() (uint64, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.main, f.ready
}

// trancheList is a copy of the committed tranches.
func (f *dmabufFeedback) trancheList() []dmabufTranche {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]dmabufTranche(nil), f.tranches...)
}

// destroy is zwp_linux_dmabuf_feedback_v1.destroy.
func (f *dmabufFeedback) destroy() {
	if f.Context() != nil {
		_ = writeIDs(f, 0)
		f.Context().Unregister(f)
	}
}
