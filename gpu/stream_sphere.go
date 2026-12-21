// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

func (r *Raster) streamSphere(cx, cy, radius float32, light [3]float32, rgba [4]float32) {
	if radius <= 0 || rgba[3] <= 0 {
		return
	}

	bounds := *r
	bounds.resetClip()

	x0, y0, x1, y1, ok := bounds.clipBox(cx-radius, cy-radius, cx+radius, cy+radius)
	if !ok || x1 <= r.cx0 || y1 <= r.cy0 {
		return
	}

	// Skip whole tiles without moving the subdivision grid on partial redraws.
	x0 += max(0, r.cx0-x0) / sphereSide * sphereSide
	y0 += max(0, r.cy0-y0) / sphereSide * sphereSide

	lighting := newSphereLighting(light, rgba)
	b := r.takeBatch()

	var tile sphereTile

	for y := y0; y < min(y1, r.cy1); y += sphereSide {
		for x := x0; x < min(x1, r.cx1); x += sphereSide {
			tile.x, tile.y = x, y

			tile.w, tile.h = min(sphereSide, x1-x), min(sphereSide, y1-y)
			tile.fill(&lighting, cx, cy, radius)
			tile.emit(&b, 0, 0, sphereSide)
		}
	}

	r.emitBatch(&b)
}

// Each tile shares samples between adjacent cells and subdivision levels.
const sphereSide = 8

type sphereTile struct {
	x, y, w, h int
	sample     [sphereSide + 1][sphereSide + 1][4]float32
}

func (t *sphereTile) emit(b *streamBatch, x, y, size int) {
	if x >= t.w || y >= t.h {
		return
	}

	if x+size > t.w || y+size > t.h || size > 1 && !t.linear(x, y, size) {
		half := size / 2
		t.emit(b, x, y, half)
		t.emit(b, x+half, y, half)
		t.emit(b, x, y+half, half)
		t.emit(b, x+half, y+half, half)

		return
	}

	a, c := t.sample[y][x], t.sample[y][x+size]
	d, e := t.sample[y+size][x+size], t.sample[y+size][x]

	if a[3] == 0 && c[3] == 0 && d[3] == 0 && e[3] == 0 {
		return
	}

	x0, y0 := float32(t.x+x), float32(t.y+y)
	x1, y1 := x0+float32(size), y0+float32(size)
	b.tri(vec2{x0, y0}, vec2{x1, y0}, vec2{x1, y1}, a, c, d)
	b.tri(vec2{x0, y0}, vec2{x1, y1}, vec2{x0, y1}, a, d, e)
}

// Only merge cells when both triangles reproduce every sample within one color level.
func (t *sphereTile) linear(x, y, size int) bool {
	a, d := t.sample[y][x], t.sample[y+size][x+size]
	for j := 0; j <= size; j++ {
		for i := 0; i <= size; i++ {
			v := t.sample[y+j][x+i]
			if v[3] != a[3] {
				return false
			}

			if v[3] == 0 {
				continue
			}

			c := t.sample[y][x+size]
			if j > i {
				c = t.sample[y+size][x]
			}

			u, w := float32(max(i, j))/float32(size), float32(min(i, j))/float32(size)
			if !sphereMatch(a, c, d, v, u, w) {
				return false
			}
		}
	}

	return true
}

// GPU sinks clamp bright highlights before interpolating; software clamps after.
func sphereMatch(a, c, d, v [4]float32, u, w float32) bool {
	for k := range 3 {
		p := (1-u)*a[k] + (u-w)*c[k] + w*d[k]
		if absf(p-v[k]) > 1.0/255 {
			return false
		}

		if max(a[k], c[k], d[k]) > 1 {
			q := (1-u)*min(a[k], 1) + (u-w)*min(c[k], 1) + w*min(d[k], 1)
			if absf(q-min(v[k], 1)) > 1.0/255 {
				return false
			}
		}
	}

	return true
}

func (t *sphereTile) fill(lighting *sphereLighting, cx, cy, radius float32) {
	for j := 0; j <= t.h; j++ {
		ny := (cy - float32(t.y+j)) / radius
		for i := 0; i <= t.w; i++ {
			nx := (float32(t.x+i) - cx) / radius
			d2 := nx*nx + ny*ny

			if d2 > 1 {
				t.sample[j][i] = [4]float32{}

				continue
			}

			t.sample[j][i] = lighting.shade(nx, ny, d2)
		}
	}
}
