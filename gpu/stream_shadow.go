// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// streamShadowCells emits one quad per covered pixel to preserve the exact falloff and box mask.
func (r *Raster) streamShadowCells(bbox [4]float32, rgba [4]float32,
	alphaAt func(px, py float32) float32,
) {
	x0, y0, x1, y1, ok := r.clipBox(bbox[0], bbox[1], bbox[0]+bbox[2], bbox[1]+bbox[3])
	if !ok {
		return
	}

	b := r.takeBatch()

	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			a := alphaAt(float32(px)+0.5, float32(py)+0.5)
			if !(a > 0) {
				continue
			}

			c := rgba

			c[3] = rgba[3] * a

			if !(c[3] > 0) {
				continue
			}

			b.quad(vec2{float32(px), float32(py)}, vec2{float32(px + 1), float32(py)},
				vec2{float32(px + 1), float32(py + 1)}, vec2{float32(px), float32(py + 1)}, c)
		}
	}

	r.emitBatch(&b)
}

func sdBoxMask(px, py float32, box [4]float32, boxRadius float32) (float32, bool) {
	bhw, bhh := max(box[2], 0)*0.5, max(box[3], 0)*0.5
	bcx, bcy := box[0]+bhw, box[1]+bhh
	brad := clampf(boxRadius, 0, min(bhw, bhh))
	db := sdWidgetBox(px, py, bcx, bcy, bhw, bhh, brad, CornerAll)

	if db <= -0.5 { // inside the box: the box covers the shadow
		return 0, false
	}

	return clampf(0.5+db, 0, 1), true
}

func (r *Raster) streamShadow(x, y, w, h, radius, size, alpha float32) {
	if size <= 0 || alpha <= 0 {
		return
	}

	shape := [4]float32{x, y + size*0.25, w, h}
	box := [4]float32{x, y, w, h}
	hw, hh := w*0.5, h*0.5
	rad := clampf(radius, 0, min(hw, hh))
	cx, cy := x+hw, y+size*0.25+hh
	reach := size + 1
	bbox := [4]float32{x - reach, shape[1] - reach, w + 2*reach, h + 2*reach}
	r.streamShadowCells(bbox, [4]float32{0, 0, 0, alpha}, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, radius)
		if !ok {
			return 0
		}

		d := sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll)
		if d >= size {
			return 0
		}

		t := 1 - clampf(d/size, 0, 1)

		return t * t * (3 - 2*t) * mask
	})
}

func (r *Raster) streamBoxShadow(shape [4]float32, radius, sigma float32, rgba [4]float32,
	box [4]float32, boxRadius float32,
) {
	sigma = max(sigma, 0)

	if shape[2] <= 0 || shape[3] <= 0 || rgba[3] <= 0 {
		return
	}

	reach := 3*sigma + 1
	bbox := [4]float32{
		shape[0] - reach, shape[1] - reach,
		shape[2] + 2*reach, shape[3] + 2*reach,
	}
	hw, hh := shape[2]*0.5, shape[3]*0.5
	cx, cy := shape[0]+hw, shape[1]+hh
	rad := clampf(radius, 0, min(hw, hh))

	r.streamShadowCells(bbox, rgba, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, boxRadius)
		if !ok {
			return 0
		}

		if sigma < 0.25 {
			return clampf(0.5-sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll), 0, 1) * mask
		}

		return shadowGauss(px-cx, py-cy, hw, hh, rad, sigma) * mask
	})
}
