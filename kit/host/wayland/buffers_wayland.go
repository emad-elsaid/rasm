//go:build linux && !js

// Shared-memory buffers, damage blits and presenting.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"unsafe"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// Buf is one wl_shm buffer and its mapping (Buf in the C).
type Buf struct {
	buffer *wl.Buffer
	data   []byte
	size   int
	w, h   int
	busy   bool
	valid  bool
}

func (h *hostState) bufferRelease(win *Window, b *wl.Buffer) {
	h.post(func() {
		if d := win.dma; d != nil {
			for i := range d.bufs {
				if d.bufs[i] == b {
					d.busy[i] = false
				}
			}
		}
		for i := range win.bufs {
			if win.bufs[i].buffer == b {
				win.bufs[i].busy = false
			}
		}
	})
}

func (b *Buf) destroy() {
	if b.buffer != nil {
		_ = b.buffer.Destroy()
	}
	if b.data != nil {
		_ = unix.Munmap(b.data)
	}
	*b = Buf{}
}

func (h *hostState) bufCreate(win *Window, b *Buf, w, hgt int) bool {
	stride := w * 4
	size := stride * hgt
	fd, err := unix.MemfdCreate("bui-shm", unix.MFD_CLOEXEC)
	if err != nil {
		return false
	}
	ok := false
	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()
	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		return false
	}
	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return false
	}
	pool, err := h.shm.CreatePool(fd, int32(size))
	if err != nil {
		_ = unix.Munmap(data)
		return false
	}
	// ARGB8888 is premultiplied: the raster's frame when it keeps alpha
	format := uint32(wl.ShmFormatXrgb8888)
	if win.raster.Alpha() {
		format = uint32(wl.ShmFormatArgb8888)
	}
	// CreateBuffer(offset, width, height, stride, format)
	buf, err := pool.CreateBuffer(0, int32(w), int32(hgt), int32(stride), format)
	_ = pool.Destroy()
	_ = unix.Close(fd)
	ok = true
	if err != nil {
		_ = unix.Munmap(data)
		return false
	}
	buf.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, buf) })
	b.buffer = buf
	b.data = data
	b.size = size
	b.w = w
	b.h = hgt
	b.busy = false
	b.valid = false
	return true
}

// bufAcquire is buf_acquire: a buffer of the size the compositor is not holding.
func (h *hostState) bufAcquire(win *Window, w, hgt int) *Buf {
	for i := range win.bufs { // a new size drops the old buffers
		b := &win.bufs[i]
		if b.buffer != nil && (b.w != w || b.h != hgt) {
			b.destroy()
		}
	}
	for i := range win.bufs {
		b := &win.bufs[i]
		if b.buffer == nil && !h.bufCreate(win, b, w, hgt) {
			continue
		}
		if !b.busy {
			return b
		}
	}
	return nil
}

func memcpyRect(dst []byte, dstW, dstH int, src []uint32, srcW int, r [4]int) {
	for y := r[1]; y < r[1]+r[3]; y++ {
		if y < 0 || y >= dstH {
			continue
		}
		n := r[2] * 4
		off := y*dstW*4 + r[0]*4
		if r[0] < 0 || off < 0 || off+n > len(dst) {
			continue
		}
		srcOff := y*srcW + r[0]
		if srcOff < 0 || srcOff+r[2] > len(src) {
			continue
		}
		row := unsafe.Slice((*byte)(unsafe.Pointer(&src[srcOff])), n)
		copy(dst[off:off+n], row)
	}
}

// blitDamage copies all or the two frames' damage into b; true means a full copy.
func blitDamage(b *Buf, px []uint32, w, hgt int, rects [][4]int, all, valid bool,
	lastRects [][4]int, lastN int, lastFull bool) bool {
	damagedAll := all || len(rects) > maxRects
	if !damagedAll && len(rects) == 1 {
		// one rect over the whole frame is a full copy (the sink path)
		r := rects[0]
		damagedAll = r[0] <= 0 && r[1] <= 0 && r[2] >= w && r[3] >= hgt
	}
	if damagedAll || !valid || lastFull {
		if len(b.data) >= w*hgt*4 && len(px) >= w*hgt {
			src := unsafe.Slice((*byte)(unsafe.Pointer(&px[0])), w*hgt*4)
			copy(b.data, src)
		}
		return true
	}
	for i := 0; i < lastN; i++ {
		memcpyRect(b.data, w, hgt, px, w, lastRects[i])
	}
	for i := 0; i < len(rects); i++ {
		memcpyRect(b.data, w, hgt, px, w, rects[i])
	}
	return false
}

// present is present: copy damage (or all) into b and commit it.
func (h *hostState) present(win *Window, b *Buf, all bool) {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()
	w := win.raster.Width()
	hgt := win.raster.Height()
	px := win.raster.Pixels()
	back := win.vulkan()
	if back != nil {
		// the sink drew into the Vulkan target: read it back for the same
		// damage copy the software raster uses
		frame, err := win.readFrame(back, w, hgt)
		if err != nil {
			win.detachVulkanLocked()
			win.gpuFailed(err)
			return // the next frame repaints in software
		}
		px = frame
	}
	var rects [][4]int
	if !all {
		rects = win.raster.Damage()
	}
	damagedAll := blitDamage(b, px, w, hgt, rects, all, b.valid, win.lastRects[:], win.lastN, win.lastFull)
	n := len(rects)
	// the surface changed only where this frame's raster did
	if damagedAll {
		_ = win.surface.DamageBuffer(0, 0, int32(w), int32(hgt))
	}
	for i := 0; !damagedAll && i < n; i++ {
		r := rects[i]
		_ = win.surface.DamageBuffer(int32(r[0]), int32(r[1]), int32(r[2]), int32(r[3]))
	}
	// the frame's own damage, not the copy
	win.lastFull = damagedAll
	win.lastN = 0
	if !damagedAll {
		win.lastN = min(n, maxRects)
		for i := 0; i < win.lastN; i++ {
			win.lastRects[i] = rects[i]
		}
	}
	b.valid = true
	b.busy = true
	win.mu.Lock()
	win.lastBuf = 0
	if &win.bufs[1] == b {
		win.lastBuf = 1
	}
	win.mu.Unlock()
	h.commit(win, b.buffer)
}

// commit arms the frame callback, sets the scale and commits buffer.
func (h *hostState) commit(win *Window, buffer *wl.Buffer) {
	cb, err := win.surface.Frame()
	if err == nil {
		win.frameCB = cb
		cb.SetDoneHandler(func(wl.CallbackDoneEvent) {
			h.post(func() { h.frameDone(win, cb) })
		})
	}
	win.mu.Lock()
	bscale, fracUsed := win.bscale, win.fracUsed
	win.mu.Unlock()
	if fracUsed {
		_ = win.surface.SetBufferScale(1)
	} else {
		_ = win.surface.SetBufferScale(int32(bscale))
	}
	_ = win.surface.Attach(buffer, 0, 0)
	_ = win.surface.Commit()
}

// presentRaster presents the window's current raster damage, acquiring a buffer.
func (h *hostState) presentRaster(win *Window, all bool) {
	win.mu.Lock()
	open, configured := win.open, win.configured
	win.mu.Unlock()
	if !open || !configured {
		return
	}
	rw, rh := win.raster.Width(), win.raster.Height()
	b := h.bufAcquire(win, max(1, rw), max(1, rh))
	if b == nil {
		win.mu.Lock()
		win.renderPending = true
		win.mu.Unlock()
		return
	}
	h.present(win, b, all)
}
