// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// AnimationProgress stores the eased fraction of a widget transition.
type AnimationProgress struct{ Anim float32 }

func (a *AnimationProgress) progress() *float32 {
	return &a.Anim
}
