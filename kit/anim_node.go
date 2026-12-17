//go:build !noanim

// Kit nodes as animation targets, through their keyed properties (port of anim/node.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/kit/anim"

func animNodeIsColor(prop int) bool {
	return prop == anim.PropColor || prop == anim.PropBackgroundColor
}

func animNodeKey(prop int) string {
	if prop == anim.PropBackgroundColor {
		return "bg"
	}

	return anim.PropName(prop)
}

// AnimationValue returns RGBA or a scalar in the first component, its unit and read status.
func (n *Node) AnimationValue(prop int) ([4]float32, int, bool) {
	k := animNodeKey(prop)
	if n == nil || k == "" {
		return [4]float32{}, anim.UnitNone, false
	}
	if animNodeIsColor(prop) {
		c, ok := GetPropColor(n, k)

		return c, anim.UnitColor, ok
	}

	return [4]float32{float32(GetPropNum(n, k))}, anim.UnitNone, true
}

// SetAnimationValue treats four components as RGBA and any other nonempty input as a scalar.
func (n *Node) SetAnimationValue(prop int, value []float32, _ int) {
	k := animNodeKey(prop)
	if n == nil || k == "" || len(value) == 0 {
		return
	}
	if len(value) == 4 {
		SetPropColor(n, k, [4]float32(value))
	} else {
		SetPropNum(n, k, float64(value[0]))
	}
}

// AnimNodeHas is BK_anim_node_has: whether node has property prop as n numbers.
func AnimNodeHas(node *Node, prop, n int) bool {
	k := animNodeKey(prop)
	if node == nil || k == "" {
		return false
	}
	if n == 4 {
		_, ok := GetPropColor(node, k)

		return ok
	}
	// a number the node doesn't have can't be read apart from a 0: writing it back tells
	return SetPropNum(node, k, GetPropNum(node, k))
}
