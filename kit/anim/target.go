// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Target replaces BKAnimClass and its object pointer. Use a comparable type, usually a pointer.
type Target interface {
	AnimationValue(prop int) (value [4]float32, unit int, ok bool)
	SetAnimationValue(prop int, value []float32, unit int)
}

// TargetLifecycle is optional for targets that own resources outside Go.
type TargetLifecycle interface {
	RetainAnimation()
	ReleaseAnimation()
}

func targetOwner(obj Target) Target {
	if proxy, ok := obj.(interface{ AnimationTarget() Target }); ok {
		return proxy.AnimationTarget()
	}

	return obj
}
