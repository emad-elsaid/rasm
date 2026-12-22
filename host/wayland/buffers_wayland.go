//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Shared-memory buffers, damage blits and presenting.

package wayland

import (
	"math"
	"time"
	"unsafe"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// Buf holds a wl_shm buffer and its memory mapping.
type Buf struct {
	buffer *wl.Buffer
	data   []byte
	size   int
	w, h   int
	busy   bool
	valid  bool
	// damage missed while another buffer was presented
	miss         [][4]int
	missedPixels int
	missFull     bool
}

// addMiss accumulates damage for a buffer that was not presented.
func (b *Buf) addMiss(rects [][4]int) {
	if b.missFull {
		return
	}

	for _, r := range rects {
		b.missedPixels += r[2] * r[3]
		if b.missedPixels >= b.w*b.h {
			b.resetMiss(true)

			return
		}

		b.miss = append(b.miss, r)
	}
}

func (b *Buf) resetMiss(full bool) {
	b.miss = b.miss[:0]
	b.missedPixels = 0
	b.missFull = full
}

func (h *hostState) bufferRelease(win *Window, b *wl.Buffer) {
	h.post(func() {
		win.mu.Lock()

		win.holdUntil = time.Time{}
		win.mu.Unlock()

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

func (h *hostState) bufCreate(win *Window, w, hgt int) (Buf, error) {
	if w <= 0 || hgt <= 0 || w > math.MaxInt32/4/hgt {
		return Buf{}, unix.EINVAL
	}

	stride := w * 4
	size := stride * hgt

	fd, err := unix.MemfdCreate("rasm-shm", unix.MFD_CLOEXEC)
	if err != nil {
		return Buf{}, err
	}

	ok := false

	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()

	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		return Buf{}, err
	}

	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return Buf{}, err
	}

	pool, err := h.shm.CreatePool(fd, coordinate(size))
	if err != nil {
		_ = unix.Munmap(data)

		return Buf{}, err
	}

	// ARGB8888 is premultiplied: the raster's frame when it keeps alpha
	format := uint32(wl.ShmFormatXrgb8888)
	if win.raster.Alpha() {
		format = uint32(wl.ShmFormatArgb8888)
	}

	// CreateBuffer(offset, width, height, stride, format)
	buf, err := pool.CreateBuffer(0, coordinate(w), coordinate(hgt), coordinate(stride), format)

	_ = pool.Destroy()
	_ = unix.Close(fd)
	ok = true

	if err != nil {
		_ = unix.Munmap(data)

		return Buf{}, err
	}

	buf.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, buf) })

	return Buf{buffer: buf, data: data, size: size, w: w, h: hgt}, nil
}

// bufAcquire obtains a correctly sized buffer not held by the compositor.
func (h *hostState) bufAcquire(win *Window, w, hgt int) (*Buf, error) {
	for i := range win.bufs { // a new size drops the old buffers
		b := &win.bufs[i]
		if b.buffer != nil && (b.w != w || b.h != hgt) {
			b.destroy()
		}
	}

	for i := range win.bufs {
		b := &win.bufs[i]
		if b.buffer == nil {
			created, err := h.bufCreate(win, w, hgt)
			if err != nil {
				return nil, err
			}

			*b = created
		}

		if !b.busy {
			return b, nil
		}
	}

	return nil, nil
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
	if all {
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
func blitDamage(b *Buf, px []uint32, w, hgt int, rects [][4]int, copyAll bool) bool {
	if copyAll {
		if len(b.data) >= w*hgt*4 && len(px) >= w*hgt {
			src := unsafe.Slice((*byte)(unsafe.Pointer(&px[0])), w*hgt*4)
			copy(b.data, src)
		}

		return true
	}

	for _, r := range b.miss {
		memcpyRect(b.data, w, hgt, px, w, r)
	}

	for i := range rects {
		memcpyRect(b.data, w, hgt, px, w, rects[i])
	}

	return false
}

// present copies the damaged regions or the full frame into b and commits it.
func (h *hostState) present(win *Window, b *Buf, all bool) error {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()

	w := win.raster.Width()
	hgt := win.raster.Height()

	var rects [][4]int

	if !all {
		rects = win.raster.Damage()
	}

	frameAll := damageIsFull(rects, all, w, hgt)
	full := needsFullCopy(b, frameAll)

	if back := win.vulkan(); back != nil {
		if err := b.readFrame(back, rects, full); err != nil {
			win.detachVulkanLocked()
			win.gpuFailed(err)

			return err
		}
	} else {
		full = blitDamage(b, win.raster.Pixels(), w, hgt, rects, full)
	}

	n := len(rects)

	if full {
		if err := win.surface.DamageBuffer(0, 0, coordinate(w), coordinate(hgt)); err != nil {
			h.setErr(err)

			return err
		}
	}

	for i := 0; !full && i < n; i++ {
		r := rects[i]
		if err := win.surface.DamageBuffer(
			coordinate(r[0]),
			coordinate(r[1]),
			coordinate(r[2]),
			coordinate(r[3]),
		); err != nil {
			h.setErr(err)

			return err
		}
	}

	if err := h.commit(win, b.buffer); err != nil {
		h.setErr(err)

		return err
	}

	win.recordDamage(b, frameAll, rects)

	return nil
}

func (win *Window) recordDamage(b *Buf, frameAll bool, rects [][4]int) {
	b.resetMiss(false)

	b.valid = true
	b.busy = true

	for i := range win.bufs {
		o := &win.bufs[i]
		if o == b {
			continue
		}

		if frameAll {
			o.resetMiss(true)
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

func (h *hostState) requestFrameCallback(win *Window) (bool, error) {
	if !win.VSync() || win.frameCB != nil {
		return false, nil
	}

	cb, err := win.surface.Frame()
	if err != nil {
		return false, err
	}

	win.frameCB = cb
	cb.SetDoneHandler(func(wl.CallbackDoneEvent) {
		h.post(func() { h.frameDone(win, cb) })
	})

	return true, nil
}

// commit requests pacing when enabled, sets the scale and commits the buffer.
func (h *hostState) commit(win *Window, buffer *wl.Buffer) error {
	if _, err := h.requestFrameCallback(win); err != nil {
		return err
	}

	win.mu.Lock()

	bscale, fracUsed := win.bscale, win.fracUsed
	win.mu.Unlock()

	if fracUsed {
		bscale = 1
	}

	if err := win.surface.SetBufferScale(int32(bscale)); err != nil {
		return err
	}

	if err := win.surface.Attach(buffer, 0, 0); err != nil {
		return err
	}

	return win.surface.Commit()
}

// presentRaster presents the window's current raster damage, acquiring a buffer.
func (h *hostState) presentRaster(win *Window, all bool) error {
	win.mu.Lock()

	open, configured := win.open, win.configured
	win.mu.Unlock()

	if !open || !configured {
		return nil
	}

	if err := h.err(); err != nil {
		return err
	}

	rw, rh := win.raster.Width(), win.raster.Height()

	b, err := h.bufAcquire(win, max(1, rw), max(1, rh))
	if err != nil {
		return err
	}

	if b == nil {
		win.mu.Lock()

		win.renderPending = true
		win.mu.Unlock()

		return nil
	}

	return h.present(win, b, all)
}
