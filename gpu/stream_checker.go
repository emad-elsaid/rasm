// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/internal/colorfield"

// Keep the original pixel lattice and phase even when the clip starts mid-cell.
func checkerSpan(start, origin, end float32) (int, float32) {
	cell := int((start - origin) / colorfield.CheckerSize)

	next := start + 1
	for next < end && int((next-origin)/colorfield.CheckerSize) == cell {
		next++
	}

	return cell, next
}
