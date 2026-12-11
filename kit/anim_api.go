// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/kit/anim"

type Ease = anim.Ease
type MotionVars = anim.MotionVars
type Track = anim.Track

const (
	MotionInertiaKind = anim.MotionInertiaKind
	MotionSpringKind  = anim.MotionSpringKind
	MotionTweenKind   = anim.MotionTweenKind
	PropX             = anim.PropX
	UnitColor         = anim.UnitColor
)

var (
	AnimAvailable            = anim.AnimAvailable
	AnimParseValue           = anim.AnimParseValue
	AnimProp                 = anim.AnimProp
	AnimSetTimeScale         = anim.AnimSetTimeScale
	AnimTick                 = anim.AnimTick
	EaseBezier               = anim.EaseBezier
	EaseParse                = anim.EaseParse
	MotionClampRepeat        = anim.MotionClampRepeat
	MotionVarsDefault        = anim.MotionVarsDefault
	MotionVarsMotionDefaults = anim.MotionVarsMotionDefaults
	SpringBounce             = anim.SpringBounce
	SpringDefault            = anim.SpringDefault
	SpringDuration           = anim.SpringDuration
	Tween                    = anim.Tween
)
