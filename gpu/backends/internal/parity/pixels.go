// SPDX-License-Identifier: GPL-3.0-or-later

package parity

// CompareNonEdge returns non-edge pixel count and worst channel diff.
func CompareNonEdge(a, b []uint32) (count, worst int) {
	w := Width
	h := min(len(a), len(b)) / w

	for y := range h {
		for x := range w {
			if edge(a, x, y, h) || edge(b, x, y, h) {
				continue
			}

			i := y*w + x
			count++

			for s := 0; s < 24; s += 8 {
				if d := abs(int(a[i]>>s&0xFF) - int(b[i]>>s&0xFF)); d > worst {
					worst = d
				}
			}
		}
	}

	return count, worst
}

func edge(px []uint32, x, y, h int) bool {
	w := Width

	i := y*w + x
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w || ny >= h {
			continue
		}

		j := ny*w + nx
		for s := 0; s < 24; s += 8 {
			if abs(int(px[i]>>s&0xFF)-int(px[j]>>s&0xFF)) > 8 {
				return true
			}
		}
	}

	return false
}

// LineCentroid returns the green band's vertical center of mass in Scene.
func LineCentroid(px []uint32) (float64, int) {
	var sum float64

	n := 0

	for y := 44; y < 52; y++ {
		for x := 10; x < 54; x++ {
			v := px[y*Width+x]
			g := int(v >> 8 & 0xFF)
			r := int(v >> 16 & 0xFF)
			b := int(v & 0xFF)

			if g > 128 && r < 32 && b < 32 {
				sum += float64(y) + 0.5
				n++
			}
		}
	}

	if n == 0 {
		return 0, 0
	}

	return sum / float64(n), n
}

// FrameDiff returns mean RGB diff and the count over 24 per channel.
func FrameDiff(a, b []uint32) (mean float64, bad int) {
	n := min(len(a), len(b))

	var sum int64

	for i := range n {
		ar, ag, ab := int(a[i]>>16&0xFF), int(a[i]>>8&0xFF), int(a[i]&0xFF)
		br, bg, bb := int(b[i]>>16&0xFF), int(b[i]>>8&0xFF), int(b[i]&0xFF)
		dr, dg, db := abs(ar-br), abs(ag-bg), abs(ab-bb)

		sum += int64(dr + dg + db)

		if max(dr, dg, db) > 24 {
			bad++
		}
	}

	if n == 0 {
		return 0, 0
	}

	return float64(sum) / float64(n*3), bad
}

// CountNear counts pixels within tolerance of an RGB triple.
func CountNear(px []uint32, rgb uint32, tol int) int {
	n := 0

	for _, v := range px {
		dr := abs(int(v>>16&0xFF) - int(rgb>>16&0xFF))
		dg := abs(int(v>>8&0xFF) - int(rgb>>8&0xFF))
		db := abs(int(v&0xFF) - int(rgb&0xFF))

		if max(dr, dg, db) <= tol {
			n++
		}
	}

	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// CountBright counts pixels with all three channels above 64.
func CountBright(px []uint32) int {
	n := 0

	for _, v := range px {
		if v>>16&0xFF > 64 && v>>8&0xFF > 64 && v&0xFF > 64 {
			n++
		}
	}

	return n
}

// RGBDiff returns the largest channel difference and differing channel count over shared pixels.
func RGBDiff(got, want []uint32) (worst, count int) {
	for i := range min(len(got), len(want)) {
		for shift := 0; shift < 24; shift += 8 {
			d := abs(int(got[i]>>shift&255) - int(want[i]>>shift&255))

			worst = max(worst, d)

			if d != 0 {
				count++
			}
		}
	}

	return worst, count
}
