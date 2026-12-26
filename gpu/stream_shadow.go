// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/internal/scalar"

func sdBoxMask(px, py float32, box [4]float32, boxRadius float32) (float32, bool) {
	bhw, bhh := max(box[2], 0)*0.5, max(box[3], 0)*0.5
	bcx, bcy := box[0]+bhw, box[1]+bhh
	brad := scalar.Clamp(boxRadius, 0, min(bhw, bhh))
	db := sdWidgetBox(px, py, bcx, bcy, bhw, bhh, brad, CornerAll)

	if db <= -0.5 { // inside the box: the box covers the shadow
		return 0, false
	}

	return scalar.Clamp(0.5+db, 0, 1), true
}
