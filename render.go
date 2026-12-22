// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// rectOverlap excludes rectangles that only touch at their edges.
func rectOverlap(a, b Rect) bool {
	return a.Xmin < b.Xmax && b.Xmin < a.Xmax && a.Ymin < b.Ymax && b.Ymin < a.Ymax
}

func rectUnion(a, b Rect) Rect {
	if b.Xmin < a.Xmin {
		a.Xmin = b.Xmin
	}

	if b.Ymin < a.Ymin {
		a.Ymin = b.Ymin
	}

	if b.Xmax > a.Xmax {
		a.Xmax = b.Xmax
	}

	if b.Ymax > a.Ymax {
		a.Ymax = b.Ymax
	}

	return a
}
