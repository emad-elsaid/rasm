// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "math"

// Texture owns straight-alpha RGBA8 pixels. Do not copy or mutate it during rendering.
type Texture struct {
	w, h int
	rgba []byte // nil for a render target
	gen  uint32
}

// TextureBytes returns the RGBA8 byte count or zero for invalid sizes or allocations over 1 GiB.
func TextureBytes(w, h int) int {
	if w <= 0 || h <= 0 || w > (1<<30)/4/h {
		return 0
	}

	return w * h * 4
}

// NewTexture copies straight RGBA8 pixels, using transparent black for nil and a tight stride for zero pitch.
func NewTexture(w, h int, rgba []byte, pitch int) *Texture {
	return NewTextureWithBudget(w, h, rgba, pitch, 0)
}

// NewTextureWithBudget applies an additional byte limit when budget is positive.
func NewTextureWithBudget(w, h int, rgba []byte, pitch, budget int) *Texture {
	n := TextureBytes(w, h)
	if n == 0 || budget > 0 && n > budget {
		return nil
	}

	t := &Texture{w: w, h: h, gen: 1, rgba: make([]byte, n)}
	if rgba != nil {
		if pitch <= 0 {
			pitch = w * 4
		}

		texCopy(t, 0, 0, w, h, rgba, pitch)
	}

	return t
}

// Update copies a clipped block of pixels at x, y.
func (t *Texture) Update(x, y, w, h int, rgba []byte, pitch int) bool {
	if t == nil || t.rgba == nil || rgba == nil {
		return false // a render target has no CPU copy
	}

	x1, y1 := addSat(x, w), addSat(y, h)
	outside := x >= t.w || y >= t.h || x1 <= 0 || y1 <= 0

	if w <= 0 || h <= 0 || outside {
		return true
	}

	if pitch <= 0 {
		if w > maxInt/4 {
			return true // no buffer can hold that row
		}

		pitch = w * 4
	}

	if !texCopy(t, x, y, w, h, rgba, pitch) {
		return true // nothing was copied: no new generation
	}

	t.gen++

	return true
}

// Free releases the pixels and invalidates the texture for all borrowers.
func (t *Texture) Free() {
	if t != nil {
		*t = Texture{}
	}
}

// Size reports a live texture's dimensions.
func (t *Texture) Size() (w, h int, ok bool) {
	if t == nil || t.rgba == nil {
		return 0, 0, false
	}

	return t.w, t.h, true
}

// Data borrows read-only pixels and their upload generation until the next Update or Free.
func (t *Texture) Data() (w, h int, rgba []byte, gen uint32, ok bool) {
	if t == nil || t.rgba == nil {
		return 0, 0, nil, 0, false
	}

	return t.w, t.h, t.rgba, t.gen, true
}

// texCopy clips source and destination together and reports whether it copied any pixels.
func texCopy(t *Texture, x, y, w, h int, src []byte, pitch int) bool {
	if t == nil || t.rgba == nil {
		return false
	}

	if pitch <= 0 || w <= 0 || h <= 0 {
		return false
	}

	sx, sy := 0, 0
	if x < 0 {
		sx, w, x = -x, w+x, 0
	}

	if y < 0 {
		sy, h, y = -y, h+y, 0
	}

	if sx < 0 || sy < 0 { // negating the minimum int wraps
		return false
	}

	if w > t.w-x {
		w = t.w - x
	}

	if h > t.h-y {
		h = t.h - y
	}

	if w <= 0 || h <= 0 {
		return false
	}

	if !texSourceFits(len(src), pitch, sx, sy, w, h) {
		return false
	}

	for row := range h {
		off := (sy+row)*pitch + sx*4
		dst := t.rgba[((y+row)*t.w+x)*4 : ((y+row)*t.w+x+w)*4]
		copy(dst, src[off:off+w*4])
	}

	return true
}

// Bound each product before multiplying to avoid integer overflow.
func texSourceFits(avail, pitch, sx, sy, w, h int) bool {
	if sx > avail/4 {
		return false
	}

	avail -= sx * 4
	if w > avail/4 {
		return false
	}

	avail -= w * 4
	if sy > 0 {
		if pitch > avail || sy > avail/pitch {
			return false
		}

		avail -= sy * pitch
	}

	if h > 1 {
		if pitch > avail || h-1 > avail/pitch {
			return false
		}
	}

	return true
}

const (
	maxInt = math.MaxInt
	minInt = math.MinInt
)

// addSat is a+b clamped to the int range, so clip math cannot wrap.
func addSat(a, b int) int {
	s := a + b
	if b > 0 && s < a {
		return maxInt
	}

	if b < 0 && s > a {
		return minInt
	}

	return s
}
