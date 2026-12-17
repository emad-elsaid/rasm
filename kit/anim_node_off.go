//go:build noanim

// The kit-node animation class without the engine (noanim): inert.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// AnimationValue reports that no animated properties are available in a noanim build.
func (*Node) AnimationValue(int) ([4]float32, int, bool) {
	return [4]float32{}, 0, false
}

// SetAnimationValue ignores animation updates in a noanim build.
func (*Node) SetAnimationValue(int, []float32, int) {}

// AnimNodeHas is BK_anim_node_has.
func AnimNodeHas(node *Node, prop, n int) bool {
	return false
}
