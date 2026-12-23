// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// PixmapKey identifies one frame of immutable pixels; its zero value forces an upload on every draw.
type PixmapKey struct {
	buffer *byte
	frame  int
}

// NewPixmapKey returns a unique key for a new or updated pixel buffer.
func NewPixmapKey() PixmapKey {
	return PixmapKey{buffer: new(byte)}
}

// WithFrame selects a frame in the same buffer, preserving the zero key for volatile pixels.
func (k PixmapKey) WithFrame(frame int) PixmapKey {
	if k.buffer != nil {
		k.frame = frame
	}

	return k
}
