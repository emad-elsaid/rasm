// Shared node helpers for the ui feature packages.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "github.com/emad-elsaid/bui-go/kit"

// OnOff converts a boolean property to the kit's 0/1 float value.
func OnOff(v bool) float64 { return kit.Btof(v) }

// FindClass is a depth-first class lookup below n, excluding n itself.
func FindClass(n *kit.Node, cls *kit.Class) *kit.Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Kids {
		if kit.SameClass(c, cls) {
			return c
		}
		if d := FindClass(c, cls); d != nil {
			return d
		}
	}
	return nil
}
