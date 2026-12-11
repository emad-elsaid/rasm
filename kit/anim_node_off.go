//go:build noanim

// The kit-node animation class without the engine (noanim): inert.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/kit/anim"

// AnimNode is BK_anim_node.
var AnimNode = anim.AnimClass{}

// AnimNodeHas is BK_anim_node_has.
func AnimNodeHas(node *Node, prop, n int) bool { return false }
