// Fuzz the expression parser and evaluator: arbitrary text must never
// panic, and a valid expression must evaluate without panicking.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import "testing"

func FuzzParseExpr(f *testing.F) {
	for _, s := range []string{
		"1", "1+2*3", "2^3^2", "(1+2)*3", "-1", "1/0", "sqrt(2)",
		"pi", "2*pi", "1e308*1e308", "1/3+2^2", "", " ", "(", ")",
		"sin(cos(tan(1)))", "floor(1.5)+ceil(0.5)", "1++2", "1..2",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		e, err := ParseExpr(s, nil)
		if err != nil {
			return
		}
		_, _ = e.Eval(nil)
		// with one parameter, a bare name must not crash either
		p, err := ParseExpr(s, []string{"x"})
		if err == nil {
			_, _ = p.Eval([]float64{2})
		}
	})
}
