// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// Texture owns straight-alpha RGBA8 pixels. Do not copy or mutate it during rendering.
type Texture struct {
	w, h int
	rgba []byte // nil for a render target
	gen  uint32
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
