// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// AnimationProgress stores the eased fraction of a widget transition.
type AnimationProgress struct{ Anim float32 }

func (a *AnimationProgress) progress() *float32 {
	return &a.Anim
}

type transitioning interface{ progress() *float32 }

func animTarget(n *Base) float32 {
	if c, ok := n.Widget.(Animator); ok {
		return c.AnimTarget()
	}

	if collapsed(n) {
		return 0
	}

	return 1
}
