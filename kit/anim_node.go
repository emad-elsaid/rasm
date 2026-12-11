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
	return anim.AnimPropName(prop)
}

func animNodeGet(obj any, prop int, rValue *[4]float32, rUnit *int) int {
	n, ok := obj.(*Node)
	if !ok {
		return 0
	}
	k := animNodeKey(prop)
	if k == "" {
		return 0
	}
	if animNodeIsColor(prop) {
		*rUnit = anim.UnitColor
		c, ok := GetPropColor(n, k)
		if !ok {
			return 0
		}
		*rValue = c
		return 4
	}
	*rUnit = anim.UnitNone
	rValue[0] = float32(GetPropNum(n, k))
	return 1
}

func animNodeSet(obj any, prop int, value []float32, n, unit int) {
	_ = unit // kit values are plain numbers
	node, ok := obj.(*Node)
	if !ok {
		return
	}
	k := animNodeKey(prop)
	if k == "" {
		return
	}
	if n == 4 {
		if len(value) < 4 {
			return
		}
		var c [4]float32
		copy(c[:], value[:4])
		SetPropColor(node, k, c)
	} else {
		SetPropNum(node, k, float64(value[0]))
	}
}

// AnimNode is BK_anim_node: kit nodes as animation targets.
var AnimNode = anim.AnimClass{Get: animNodeGet, Set: animNodeSet}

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
