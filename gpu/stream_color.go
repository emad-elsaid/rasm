// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

func gradColor(x, y, w, h float32, tl, tr, br, bl [4]float32, px, py float32) [4]float32 {
	u := clampf((px-x)/w, 0, 1)
	v := clampf((py-y)/h, 0, 1)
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

func (r *Raster) streamGradient(x, y, w, h float32, tl, tr, br, bl [4]float32) {
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	b := r.takeBatch()
	// Constant opacity makes a one-axis ramp linear even after premultiplication.
	horizontal := tl == bl && tr == br
	vertical := tl == tr && bl == br
	linear := tl[3] == br[3] && (horizontal || vertical)

	if linear && normalizedColor(tl) && normalizedColor(br) {
		b.tri(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, tl, tr, br)
		b.tri(vec2{x, y}, vec2{x + w, y + h}, vec2{x, y + h}, tl, br, bl)
		r.emitBatch(&b)

		return
	}

	const grid = 8

	at := func(i, j int) vec2 {
		return vec2{x + w*float32(i)/grid, y + h*float32(j)/grid}
	}

	col := func(i, j int) [4]float32 {
		p := at(i, j)

		return gradColor(x, y, w, h, tl, tr, br, bl, p[0], p[1])
	}
	for j := range grid {
		for i := range grid {
			p00, p10 := at(i, j), at(i+1, j)
			p11, p01 := at(i+1, j+1), at(i, j+1)
			c00, c10, c11, c01 := col(i, j), col(i+1, j), col(i+1, j+1), col(i, j+1)
			b.tri(p00, p10, p11, c00, c10, c11)
			b.tri(p00, p11, p01, c00, c11, c01)
		}
	}

	r.emitBatch(&b)
}

func (r *Raster) streamHSVCircle(cx, cy, radius, value float32) {
	if radius <= 0 {
		return
	}

	if _, _, _, _, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1); !ok {
		return
	}

	n := circleSegs(radius, radius)
	at := func(px, py float32) [4]float32 {
		dx, dy := px-cx, py-cy
		dist := sqrtf(dx*dx + dy*dy)

		return wheelColor(dx, dy, dist/radius, value)
	}
	// Hue stays constant along each radius while saturation varies linearly.
	const rings = 6

	prev := ellipsePath(cx, cy, 0, 0, n)
	b := r.takeBatch()

	for k := 1; k <= rings; k++ {
		f := float32(k) / rings

		path := ellipsePath(cx, cy, radius*f, radius*f, n)
		for i := range n {
			j := (i + 1) % n
			c00, c10 := at(prev[i][0], prev[i][1]), at(prev[j][0], prev[j][1])
			c11, c01 := at(path[j][0], path[j][1]), at(path[i][0], path[i][1])
			b.tri(prev[i], prev[j], path[j], c00, c10, c11)
			b.tri(prev[i], path[j], path[i], c00, c11, c01)
		}

		prev = path
	}

	r.emitBatch(&b)
}
