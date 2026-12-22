//go:build noanim

// SPDX-License-Identifier: GPL-3.0-or-later

// Rasm-node animation class without the engine (noanim): inert.

package rasm

func animationValue(*Base, int) ([4]float32, int, bool) {
	return [4]float32{}, 0, false
}

func setAnimationValue(*Base, int, []float32, int) {}

// AnimNodeHas always returns false in noanim builds.
func AnimNodeHas(Widget, int, int) bool {
	return false
}
