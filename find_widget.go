// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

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
