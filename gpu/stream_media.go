// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "github.com/emad-elsaid/rasm/internal/scalar"

func fallbackColor(img *Pixmap, src *[4]float32) ([4]float32, bool) {
	sx, sy, sw, sh := 0, 0, img.W, img.H
	if src != nil {
		sx = scalar.Clamp(int(src[0]), 0, img.W)
		sy = scalar.Clamp(int(src[1]), 0, img.H)
		sw = scalar.Clamp(int(src[2]), 0, img.W-sx)
		sh = scalar.Clamp(int(src[3]), 0, img.H-sy)
	}

	var c [4]float32

	if img.Format == PixmapARGB {
		if img.PX == nil || sw <= 0 || sh <= 0 {
			return [4]float32{}, false // the CPU draws nothing without pixels
		}

		var sr, sg, sb, sa uint64

		n := 0
		stepX := max(1, sw/16)

		stepY := max(1, sh/16)
		for py := sy; py < sy+sh; py += stepY {
			for px := sx; px < sx+sw; px += stepX {
				v := img.PX[py*img.W+px]
				a := uint64(v >> 24)

				sr += uint64((v>>16)&0xFF) << 8
				sg += uint64((v>>8)&0xFF) << 8
				sb += uint64(v&0xFF) << 8
				sa += a
				n++
			}
		}

		if n == 0 || sa == 0 { // fully transparent: nothing to emit
			return [4]float32{}, false
		}

		c[0] = scalar.Clamp(float32((sr+sa/2)/sa)/255, 0, 1)
		c[1] = scalar.Clamp(float32((sg+sa/2)/sa)/255, 0, 1)
		c[2] = scalar.Clamp(float32((sb+sa/2)/sa)/255, 0, 1)
		c[3] = float32(sa/uint64(n)) / 255
	} else {
		c = [4]float32{0.5, 0.5, 0.5, 1} // NV12 placeholder without an Image sink
	}

	return c, true
}

func meshIndices(count uint64, n int, at func(int) uint32) []uint32 {
	ids := make([]uint32, 0, n)
	for i := 0; i+2 < n; i += 3 {
		a, c, d := at(i), at(i+1), at(i+2)
		if uint64(max(a, c, d)) >= count {
			continue
		}

		ids = append(ids, a, c, d)
	}

	return ids
}
