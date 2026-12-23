// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import "github.com/emad-elsaid/rasm/gpu"

// ImageKey distinguishes immutable frames and reusable upload slots for volatile pixels.
type ImageKey struct {
	Content gpu.PixmapKey
	Pixels  uintptr
	W, H    int
	Format  gpu.PixmapFormat
	Nearest bool
}

// ImageKeyOf uses backing storage identity only when the image has no content key.
func ImageKeyOf(img *gpu.Pixmap, nearest bool) ImageKey {
	key := ImageKey{Content: img.Key, W: img.W, H: img.H, Format: img.Format, Nearest: nearest}
	if key.Content == (gpu.PixmapKey{}) {
		key.Pixels = PixmapPtr(img)
	}

	return key
}
