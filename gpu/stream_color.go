// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/internal/scalar"

func gradColor(x, y, w, h float32, tl, tr, br, bl [4]float32, px, py float32) [4]float32 {
	u := scalar.Clamp((px-x)/w, 0, 1)
	v := scalar.Clamp((py-y)/h, 0, 1)
	left := lerp4(tl, bl, v)
	right := lerp4(tr, br, v)

	return lerp4(left, right, u)
}

func normalizedColor(c [4]float32) bool {
	for _, v := range c {
		if !(v >= 0 && v <= 1) {
			return false
		}
	}

	return true
}
