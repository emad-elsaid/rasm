// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// OnOff converts a boolean property to the kit's 0/1 float value.
func OnOff(v bool) float64 {
	return Btof(v)
}

// FindWidget searches descendants depth-first, excluding n itself.
func FindWidget(w Widget, match func(*Base) bool) *Base {
	n := BaseOf(w)
	if n == nil {
		return nil
	}

	for _, c := range n.Kids {
		if match(c) {
			return c
		}
		if d := FindWidget(c, match); d != nil {
			return d
		}
	}

	return nil
}
