// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "math"

// GeometryCache reuses sampled curves across rasters on one UI goroutine.
type GeometryCache struct {
	arcs [2][]vec2
}

func (c *GeometryCache) corners(segs int) []vec2 {
	n := 4 * (segs + 1)
	for _, points := range c.arcs {
		if len(points) == n {
			return points
		}
	}

	points := make([]vec2, n)
	step := float32(math.Pi/2) / float32(segs)

	for corner, start := range [...]float32{float32(math.Pi), 1.5 * float32(math.Pi), 0, 0.5 * float32(math.Pi)} {
		for i := range segs + 1 {
			sin, cos := math.Sincos(float64(start + step*float32(i)))

			points[corner*(segs+1)+i] = vec2{float32(cos), float32(sin)}
		}
	}

	if segs <= 128 {
		c.arcs[1], c.arcs[0] = c.arcs[0], points
	}

	return points
}
