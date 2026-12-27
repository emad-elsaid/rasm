// SPDX-License-Identifier: GPL-3.0-or-later

package expr

import (
	"math"
	"strings"
)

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

// EvalPair evaluates two comma-separated numeric expressions.
func EvalPair(s string) (first, second float64, ok bool) {
	a, b, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, false
	}

	x, xok := EvalNumber(a)
	y, yok := EvalNumber(b)

	return x, y, xok && yok
}
