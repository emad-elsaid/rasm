// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"time"

	"github.com/emad-elsaid/rasm/core"
)

type virtualHost interface{ UIClock() time.Duration }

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

// EvalNumber evaluates an expression and reports success only for a finite result.
func EvalNumber(expr string) (float64, bool) {
	e, err := core.ParseExpr(expr, nil)
	if err != nil {
		return 0, false
	}

	v, status := e.Eval(nil)
	if status != core.EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}

	return v, true
}
