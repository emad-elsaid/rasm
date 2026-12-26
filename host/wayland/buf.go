//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Shared-memory buffers, damage blits and presenting.

package wayland

import (
	"fmt"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// Buf holds a wl_shm buffer and its memory mapping.
type Buf struct {
	buffer *client.Buffer
	data   []byte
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

func (b *Buf) destroy() {
	if b.buffer != nil {
		_ = b.buffer.Destroy()
	}

	if b.data != nil {
		_ = unix.Munmap(b.data)
	}

	*b = Buf{}
}

// readFrame fills the acquired wl_shm mapping while the caller holds renderMu.
func (b *Buf) readFrame(back gpu.Readback, rects [][4]int, full bool) error {
	fw, fh := back.FrameSize()
	if fw != b.w || fh != b.h {
		return fmt.Errorf("%w: frame %dx%d, buffer %dx%d", ErrNoPresenter, fw, fh, b.w, b.h)
	}

	if fw <= 0 || fh <= 0 || fw > len(b.data)/4/fh {
		return fmt.Errorf("%w: invalid shared buffer size", ErrNoPresenter)
	}

	dst := unsafe.Slice((*uint32)(unsafe.Pointer(&b.data[0])), fw*fh)
	if full {
		return back.ReadFrame(dst)
	}

	b.addMiss(rects)

	return back.ReadFrameRegions(dst, b.miss)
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
