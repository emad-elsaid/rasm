// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import "github.com/emad-elsaid/rasm"

// FindWidget searches descendants depth-first, excluding w itself.
func FindWidget(w rasm.Widget, match func(*rasm.Base) bool) *rasm.Base {
	n := rasm.BaseOf(w)
	if n == nil {
		return nil
	}

	for _, c := range n.ChildBases() {
		if match(c) {
			return c
		}

		if d := FindWidget(c, match); d != nil {
			return d
		}
	}

	return nil
}
