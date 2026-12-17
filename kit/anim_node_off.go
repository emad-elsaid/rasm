//go:build noanim

// The kit-node animation class without the engine (noanim): inert.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

func (*Node) AnimationValue(int) ([4]float32, int, bool) {
	return [4]float32{}, 0, false
}

func (*Node) SetAnimationValue(int, []float32, int) {}

// AnimNodeHas is BK_anim_node_has.
func AnimNodeHas(node *Node, prop, n int) bool {
	return false
}
