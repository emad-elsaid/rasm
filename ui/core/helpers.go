// Shared node helpers for the ui feature packages.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "github.com/emad-elsaid/bui-go/kit"

// OnOff converts a boolean property to the kit's 0/1 float value.
func OnOff(v bool) float64 {
	return kit.Btof(v)
}

// FindWidget searches descendants depth-first, excluding n itself.
func FindWidget(n *kit.Node, match func(*kit.Node) bool) *kit.Node {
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
