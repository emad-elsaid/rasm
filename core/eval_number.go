// SPDX-License-Identifier: GPL-3.0-or-later

package core

import "math"

// EvalNumber evaluates an expression and reports success only for a finite result.
func EvalNumber(expr string) (float64, bool) {
	e, err := ParseExpr(expr, nil)
	if err != nil {
		return 0, false
	}

	v, status := e.Eval(nil)
	if status != EvalSuccess || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}

	return v, true
}
