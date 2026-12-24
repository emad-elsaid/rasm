// SPDX-License-Identifier: GPL-3.0-or-later

package text

// Pixmap holds opaque ARGB pixels in row-major order.
type Pixmap struct {
	W, H int
	PX   []uint32
}
