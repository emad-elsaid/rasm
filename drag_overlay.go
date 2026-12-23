// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// DragOverlay draws a dragged node above its siblings and tracks its last painted bounds.
type DragOverlay struct {
	Node   *Base
	Bounds image.Rectangle
	X, Y   int // Painted origin, excluding the damage margin.
}

func (lift DragOverlay) hit(x, y int) *Base {
	for p := lift.Node.Parent; p != nil; p = p.Parent {
		if !p.Visible() || !p.Contains(x, y) || p.clipExcludes(x, y) {
			return nil
		}
	}

	return Hit(lift.Node, x-lift.X+lift.Node.X, y-lift.Y+lift.Node.Y)
}
