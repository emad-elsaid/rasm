// SPDX-License-Identifier: GPL-3.0-or-later

package codec

import (
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// ClearRect clears the disposed frame's visible pixels.
func ClearRect(canvas []uint32, w int, x, y, rw, rh int) {
	for yy := y; yy < y+rh; yy++ {
		if yy < 0 {
			continue
		}

		row := yy * w
		for xx := x; xx < x+rw; xx++ {
			if xx >= 0 && xx < w && row+xx >= 0 && row+xx < len(canvas) {
				canvas[row+xx] = 0
			}
		}
	}
}

// Delay substitutes 100 ms for missing or very short frame delays.
func Delay(delay time.Duration) time.Duration {
	if delay <= 10500*time.Microsecond {
		return 100 * time.Millisecond
	}

	return delay
}

// MaxFrames limits the number of composited canvases for a valid size.
func MaxFrames(w, h int) int {
	return max(1, (1<<25)/(w*h))
}

// animMaxDecodedBytes bounds everything one animation decode may hold: the
// composited canvas of every frame plus the decoder's own frame images, at
// 4 bytes per pixel each.
const animMaxDecodedBytes = 256 << 20

// BudgetOK bounds a decoder before it allocates frame pixels. pixels is
// the sum of the frames' declared areas; the canvas and the frames together
// must stay inside animMaxDecodedBytes. Dimensions arrive from untrusted
// headers, so every product is computed in int64.
func BudgetOK(frames int, pixels int64, w, h int) bool {
	if frames <= 0 || !imbuf.ValidDimensions(w, h) {
		return false
	}

	canvas := int64(w) * int64(h)
	if canvas <= 0 || pixels <= 0 || pixels > imbuf.ImBufMaxPixels {
		return false
	}

	if frames > MaxFrames(w, h) {
		return false
	}

	return canvas*int64(frames)+pixels <= animMaxDecodedBytes/4
}

// NewAnimation allocates the frame buffer and a transparent compositing canvas.
func NewAnimation(w, h, frames, loops int) (*imbuf.ImBuf, []uint32) {
	ib := imbuf.NewImBuf(w, h, frames)
	if ib == nil {
		return nil, nil
	}

	ib.Loops = loops

	return ib, make([]uint32, w*h)
}

// Over composites a premultiplied ARGB source over the destination.
func Over(dst, src uint32) uint32 {
	sa := src >> 24
	if sa == 255 {
		return src
	}

	if src == 0 {
		return dst
	}

	ia := 255 - sa
	r := (src>>16)&0xFF + (((dst>>16)&0xFF)*ia+127)/255
	g := (src>>8)&0xFF + (((dst>>8)&0xFF)*ia+127)/255
	b := src&0xFF + ((dst&0xFF)*ia+127)/255
	a := sa + (dst>>24)*ia/255

	if r > 255 {
		r = 255
	}

	if g > 255 {
		g = 255
	}

	if b > 255 {
		b = 255
	}

	if a > 255 {
		a = 255
	}

	return a<<24 | r<<16 | g<<8 | b
}
