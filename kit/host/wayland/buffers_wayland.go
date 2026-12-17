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
	// damage missed while another buffer was presented
	missN    int
	miss     [maxRects][4]int
	missFull bool
}

// addMiss accumulates damage for a buffer that was not presented.
func (b *Buf) addMiss(rects [][4]int) {
	if b.missFull {
		return
	}

	for _, r := range rects {
		if b.missN >= maxRects {
			b.missFull, b.missN = true, 0

			return
		}
		b.miss[b.missN] = r
		b.missN++
	}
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

func (h *hostState) bufCreate(win *Window, w, hgt int) (Buf, bool) {
	stride := w * 4
	size := stride * hgt
	fd, err := unix.MemfdCreate("bui-shm", unix.MFD_CLOEXEC)
	if err != nil {
		return Buf{}, false
	}
	ok := false
	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()
	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		return Buf{}, false
	}
	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return Buf{}, false
	}
	pool, err := h.shm.CreatePool(fd, int32(size))
	if err != nil {
		_ = unix.Munmap(data)

		return Buf{}, false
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

		return Buf{}, false
	}
	buf.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, buf) })

	return Buf{buffer: buf, data: data, size: size, w: w, h: hgt}, true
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
		if b.buffer == nil {
			created, ok := h.bufCreate(win, w, hgt)
			if !ok {
				continue
			}
			*b = created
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

// damageIsFull is whether this frame's damage covers the whole surface.
func damageIsFull(rects [][4]int, all bool, w, hgt int) bool {
	if all || len(rects) > maxRects {
		return true
	}
	if len(rects) == 1 { // one rect over the whole frame (the sink path)
		r := rects[0]

		return r[0] <= 0 && r[1] <= 0 && r[2] >= w && r[3] >= hgt
	}

	return false
}

// needsFullCopy is true when this frame or the buffer's missed damage makes
// a full copy necessary.
func needsFullCopy(b *Buf, frameAll bool) bool {
	return frameAll || !b.valid || b.missFull
}

// blitDamage copies the whole frame when copyAll, else the buffer's missed
// and current damage into b; true means a full copy.
func blitDamage(b *Buf, px []uint32, w, hgt int, rects [][4]int, copyAll bool,
	lastRects [][4]int, lastN int,
) bool {
	if copyAll {
		if len(b.data) >= w*hgt*4 && len(px) >= w*hgt {
			src := unsafe.Slice((*byte)(unsafe.Pointer(&px[0])), w*hgt*4)
			copy(b.data, src)
		}

		return true
	}

	for i := range lastN {
		memcpyRect(b.data, w, hgt, px, w, lastRects[i])
	}

	for i := range rects {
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
	frameAll := damageIsFull(rects, all, w, hgt)
	full := blitDamage(b, px, w, hgt, rects, needsFullCopy(b, frameAll), b.miss[:], b.missN)
	n := len(rects)
	if full {
		_ = win.surface.DamageBuffer(0, 0, int32(w), int32(hgt))
	}

	for i := 0; !full && i < n; i++ {
		r := rects[i]
		_ = win.surface.DamageBuffer(int32(r[0]), int32(r[1]), int32(r[2]), int32(r[3]))
	}
	win.recordDamage(b, frameAll, rects)
	h.commit(win, b.buffer)
}

func (win *Window) recordDamage(b *Buf, frameAll bool, rects [][4]int) {
	b.missN, b.missFull = 0, false
	b.valid = true
	b.busy = true

	for i := range win.bufs {
		o := &win.bufs[i]
		if o == b {
			continue
		}
		if frameAll {
			o.missFull, o.missN = true, 0
		} else {
			o.addMiss(rects)
		}
	}
	win.mu.Lock()
	win.lastBuf = 0
	if &win.bufs[1] == b {
		win.lastBuf = 1
	}
	win.mu.Unlock()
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
