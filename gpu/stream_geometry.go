// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import "math"

// curveSegs bounds chord error by r*angle²/8 while preserving small shapes' sampling density.
func curveSegs(radius float32, sweep, density float64, minimum int) int {
	if !(radius > 0) {
		return minimum
	}

	const tolerance = 1.0 / 1024

	const fanBudget = (1 << 20) / (3 * 24) // 1 MiB of position and color triples

	r := float64(radius)
	n := min(r*density, sweep*math.Sqrt(r/(8*tolerance)))

	return max(minimum, int(math.Ceil(min(n, fanBudget))))
}

func arcSegs(rad float32) int {
	return curveSegs(rad, math.Pi/2, 6, 2)
}

// roundedPath samples a rounded box outline in order: four arcs joined by
// the straight edges, y down. Square corners keep their exact point.
func roundedPath(x, y, w, h, rad float32, corners, segs int) []vec2 {
	if w <= 0 || h <= 0 {
		return nil
	}

	rad = clampf(rad, 0, min(w, h)*0.5)

	var rr [4]float32

	if corners&CornerTopLeft != 0 {
		rr[0] = rad
	}

	if corners&CornerTopRight != 0 {
		rr[1] = rad
	}

	if corners&CornerBottomRight != 0 {
		rr[2] = rad
	}

	if corners&CornerBottomLeft != 0 {
		rr[3] = rad
	}

	centers := [4]vec2{
		{x + rr[0], y + rr[0]},
		{x + w - rr[1], y + rr[1]},
		{x + w - rr[2], y + h - rr[2]},
		{x + rr[3], y + h - rr[3]},
	}
	starts := [4]float32{float32(math.Pi), 1.5 * float32(math.Pi), 0, 0.5 * float32(math.Pi)}
	p := make([]vec2, 0, 4*(segs+1))
	step := (float32(math.Pi) * 0.5) / float32(segs)

	for c := range 4 {
		cx, cy, rr2 := centers[c][0], centers[c][1], rr[c]
		if rr2 <= 0 {
			for i := 0; i <= segs; i++ {
				p = append(p, vec2{cx, cy})
			}

			continue
		}

		a := starts[c]
		for i := 0; i <= segs; i++ {
			ang := a + step*float32(i)

			p = append(p, vec2{
				cx + rr2*float32(math.Cos(float64(ang))),
				cy + rr2*float32(math.Sin(float64(ang))),
			})
		}
	}

	return p
}

func circleSegs(rx, ry float32) int {
	return curveSegs(max(rx, ry), 2*math.Pi, 12, 16)
}

// ellipsePath samples an ellipse, n points, no duplicate end.
func ellipsePath(cx, cy, rx, ry float32, n int) []vec2 {
	p := make([]vec2, n)
	for i := range n {
		a := 2 * float32(math.Pi) * float32(i) / float32(n)

		p[i] = vec2{
			cx + rx*float32(math.Cos(float64(a))),
			cy + ry*float32(math.Sin(float64(a))),
		}
	}

	return p
}

// ellipseRing samples the band half pixels either side of an ellipse along
// its normal, the first-order distance the CPU coverage uses.
func ellipseRing(cx, cy, rx, ry, half float32, n int) (outer, inner []vec2) {
	outer = make([]vec2, n)

	inner = make([]vec2, n)
	for i := range n {
		a := 2 * float32(math.Pi) * float32(i) / float32(n)
		ca, sa := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		px, py := cx+rx*ca, cy+ry*sa
		nx, ny := ca/rx, sa/ry
		l := sqrtf(nx*nx + ny*ny)

		if l == 0 {
			l = 1
		}

		nx, ny = nx/l, ny/l
		outer[i] = vec2{px + nx*half, py + ny*half}
		inner[i] = vec2{px - nx*half, py - ny*half}
	}

	return outer, inner
}

// lineNormal is the unit normal of a segment.
func lineNormal(ax, ay, bx, by float32) (float32, float32) {
	vx, vy := bx-ax, by-ay
	l := sqrtf(vx*vx + vy*vy)

	if l == 0 {
		return 0, 1
	}

	return -vy / l, vx / l
}
