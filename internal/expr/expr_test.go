// SPDX-License-Identifier: GPL-3.0-or-later
package expr

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpr_Eval(t *testing.T) {
	t.Run("ExprArith", func(t *testing.T) {
		require.InDelta(t, 2*math.Pi, mustEval(t, "2*pi"), 1e-12)
		require.InDelta(t, 22.5, mustEval(t, "90/4"), 1e-12)
		require.InDelta(t, 5, mustEval(t, "05"), 1e-12) // leading zeros, as typed
		require.InDelta(t, 50.02, mustEval(t, ".5E+2 + 2.e-2"), 1e-12)
		require.InDelta(t, 6, mustEval(t, "a*2", 3), 1e-12)

		require.InDelta(t, 8, mustEval(t, "2**3"), 1e-12)
		require.InDelta(t, 9, mustEval(t, "3^2"), 1e-12)
		require.InDelta(t, -4, mustEval(t, "-2**2"), 1e-12) // power binds tighter than unary minus
		require.InDelta(t, 3, mustEval(t, "7//2"), 1e-12)
		require.InDelta(t, 1, mustEval(t, "7%2"), 1e-12)

		require.InDelta(t, 1, mustEval(t, "sin(pi/2)"), 1e-12)
		require.InDelta(t, 5, mustEval(t, "lerp(0, 10, 0.5)"), 1e-12)
		require.InDelta(t, 0.5, mustEval(t, "clamp(0.5)"), 1e-12)
		require.InDelta(t, 1, mustEval(t, "clamp(2, 0, 1)"), 1e-12)
		require.InDelta(t, 5, mustEval(t, "clamp(2, 5, 1)"), 1e-12)
		require.InDelta(t, 1, mustEval(t, "clamp(5, 5, 1)"), 1e-12)

		require.InDelta(t, 1, mustEval(t, "min(3, 1, 2)"), 1e-12)
		require.InDelta(t, 5, mustEval(t, "max(3, 1, 5, 2)"), 1e-12)
		require.InDelta(t, 60, mustEval(t, "degrees(pi/6)*2"), 1e-12)
		require.InDelta(t, 2, mustEval(t, "log(100, 10)"), 1e-12)
	})

	t.Run("ExprLogic", func(t *testing.T) {
		for _, expr := range []string{"not 1", "1 == 2", "1 != 1", "1 < 1", "2 <= 1", "1 > 1", "1 >= 2"} {
			require.InDelta(t, 0, mustEval(t, expr), 0, expr)
		}

		for _, expr := range []string{"not 0", "1 == 1", "1 != 2", "1 < 2", "1 <= 1", "2 > 1", "1 >= 1"} {
			require.InDelta(t, 1, mustEval(t, expr), 0, expr)
		}

		require.InDelta(t, 1, mustEval(t, "True and 1"), 1e-12)
		require.InDelta(t, 0, mustEval(t, "False and 1"), 1e-12)
		require.InDelta(t, 5, mustEval(t, "False or 5"), 1e-12)
		require.InDelta(t, 0, mustEval(t, "0 or 0"), 1e-12)
	})

	t.Run("ExprTernary", func(t *testing.T) {
		expr, err := ParseExpr("1 if b else 2", []string{"b"})
		require.NoError(t, err)

		result, status := expr.Eval([]float64{1})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, 1, result, 1e-12)

		result, status = expr.Eval([]float64{0})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, 2, result, 1e-12)

		// a nested ternary after an operand: the body stash must start at
		// this sub-expression, not at the stale folding barrier
		require.InDelta(t, 4, mustEval(t, "1+(2 if 0 else 3)"), 1e-12)
		require.InDelta(t, 3, mustEval(t, "1+(2 if 1 else 3)"), 1e-12)
	})

	t.Run("ExprComparisonChain", func(t *testing.T) {
		expr, err := ParseExpr("a < b < c", []string{"a", "b", "c"})
		require.NoError(t, err)

		result, status := expr.Eval([]float64{1, 2, 3})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, 1, result, 1e-12)

		result, status = expr.Eval([]float64{1, 2, 1.5})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, 0, result, 1e-12) // the chain breaks at b < c

		require.InDelta(t, 0, mustEval(t, "2 == 2 == True"), 1e-12) // chains as 2==2 and 2==1
		require.InDelta(t, 1, mustEval(t, "1 == 1 == True"), 1e-12)
	})

	t.Run("ExprErrorStatuses", func(t *testing.T) {
		expr, err := ParseExpr("1/0", nil)
		require.NoError(t, err)

		result, status := expr.Eval(nil)
		require.Equal(t, EvalDivByZero, status)
		require.True(t, math.IsInf(result, 1)) // result is still set: +inf

		expr, err = ParseExpr("0/0", nil)

		require.NoError(t, err)

		_, status = expr.Eval(nil)
		require.Equal(t, EvalMathError, status) // NaN from finite args

		expr, err = ParseExpr("log(0)", nil)

		require.NoError(t, err)

		_, status = expr.Eval(nil)
		require.Equal(t, EvalDivByZero, status)

		expr, err = ParseExpr("sqrt(-1)", nil)

		require.NoError(t, err)

		_, status = expr.Eval(nil)
		require.Equal(t, EvalMathError, status)

		// overflow is not an error under Linux hardware flags
		expr, err = ParseExpr("exp(1000)", nil)
		require.NoError(t, err)

		result, status = expr.Eval(nil)
		require.Equal(t, EvalSuccess, status)
		require.True(t, math.IsInf(result, 1))

		// a folded error is not folded away: the op survives
		expr, err = ParseExpr("1/0 + 0", nil)
		require.NoError(t, err)
		require.False(t, expr.IsConstant())

		_, status = expr.Eval(nil)
		require.Equal(t, EvalDivByZero, status)
	})

	t.Run("ExprMinMaxNaNFollowsC", func(t *testing.T) {
		// The first operand wins because 1 > NaN is false.
		expr, err := ParseExpr("min(1, a)", []string{"a"})
		require.NoError(t, err)

		result, status := expr.Eval([]float64{math.NaN()})
		require.Equal(t, EvalSuccess, status) // params are not fe-noted
		require.InDelta(t, 1, result, 1e-12)

		expr, err = ParseExpr("max(-1, a)", []string{"a"})
		require.NoError(t, err)

		result, status = expr.Eval([]float64{math.NaN()})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, -1, result, 1e-12) // -1 < NaN is false: keeps -1
	})

	t.Run("ExprOverflowIsInfinity", func(t *testing.T) {
		// Overflowing literals are accepted as infinity.
		expr, err := ParseExpr("1e400", nil)
		require.NoError(t, err)
		require.True(t, expr.IsValid())

		result, status := expr.Eval(nil)
		require.Equal(t, EvalSuccess, status) // constants are not fe-noted
		require.True(t, math.IsInf(result, 1))
		require.True(t, expr.IsConstant()) // folded to one const
	})

	t.Run("ExprSmoothstepNotesDivisionByZero", func(t *testing.T) {
		expr, err := ParseExpr("smoothstep(0, 0, 1)", nil)
		require.NoError(t, err)
		require.True(t, expr.IsValid())

		// t = 1/0 is noted before the clamp hides it
		_, status := expr.Eval(nil)
		require.Equal(t, EvalDivByZero, status)
	})
}

func TestParseExpr(t *testing.T) {
	t.Run("ExprUnicodeIdentifiersAndWhitespace", func(t *testing.T) {
		expr, err := ParseExpr("π\u2003*\u20032", []string{"π"})
		require.NoError(t, err)

		result, status := expr.Eval([]float64{3})
		require.Equal(t, EvalSuccess, status)
		require.InDelta(t, 6, result, 1e-12)
	})

	t.Run("ExprParseFailures", func(t *testing.T) {
		for _, bad := range []string{"2+", "(1", "foo", "min()", "1 if 2", "a b"} {
			expr, err := ParseExpr(bad, nil)
			require.ErrorIs(t, err, ErrInvalidExpression, "parse %q", bad)
			require.Nil(t, expr)
		}
	})

	// The nil-on-error contract: parse failures return no Expr, never an
	// invalid one, and a nil Expr stays safe to use.
	t.Run("ExprNilOnErrorContract", func(t *testing.T) {
		expr, err := ParseExpr("2+", nil)
		require.Nil(t, expr)
		require.ErrorIs(t, err, ErrInvalidExpression)

		var perr *ParseError

		require.ErrorAs(t, err, &perr)
		require.Equal(t, "2+", perr.Input)
		require.GreaterOrEqual(t, perr.Offset, 0)
		require.LessOrEqual(t, perr.Offset, len("2+"))

		require.False(t, expr.IsValid())
		require.False(t, expr.IsConstant())
		require.False(t, expr.IsUsingParam(0))

		v, status := expr.Eval(nil)
		require.Equal(t, EvalInvalid, status)
		require.Zero(t, v)
	})

	t.Run("ExprDeepNestingRejected", func(t *testing.T) {
		for _, bad := range []string{
			strings.Repeat("(", 2000) + "1" + strings.Repeat(")", 2000),
			strings.Repeat("not ", 2000) + "1",
			strings.Repeat("-", 2000) + "1",
		} {
			expr, err := ParseExpr(bad, nil)
			require.Error(t, err)
			require.Nil(t, expr)
		}
	})

	t.Run("ExprMaxStackRejectedAtParse", func(t *testing.T) {
		_, err := ParseExpr(strings.Repeat("1+(", 1100)+"1"+strings.Repeat(")", 1100), nil)
		require.Error(t, err)
	})
}

func TestExpr_IsConstant(t *testing.T) {
	// everything folds into a single CONST
	expr, err := ParseExpr("2*3+1", nil)
	require.NoError(t, err)
	require.True(t, expr.IsValid())
	require.True(t, expr.IsConstant())

	result, status := expr.Eval(nil)
	require.Equal(t, EvalSuccess, status)
	require.InDelta(t, 7, result, 1e-12)

	// parameters block folding
	expr, err = ParseExpr("a+2*3", []string{"a"})
	require.NoError(t, err)
	require.False(t, expr.IsConstant())
	require.True(t, expr.IsUsingParam(0))

	result, _ = expr.Eval([]float64{1})
	require.InDelta(t, 7, result, 1e-12)
	require.False(t, expr.IsUsingParam(1))
}

func TestExpr_IsUsingParam(t *testing.T) {
	expr, err := ParseExpr("a", []string{"a", "a"})
	require.NoError(t, err)
	require.True(t, expr.IsValid())
	require.False(t, expr.IsUsingParam(0))
	require.True(t, expr.IsUsingParam(1))

	result, status := expr.Eval([]float64{1, 2})
	require.Equal(t, EvalSuccess, status)
	require.InDelta(t, 2, result, 1e-12)
}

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

func mustEval(t *testing.T, expression string, params ...float64) float64 {
	t.Helper()

	names := make([]string, len(params))
	for i := range names {
		names[i] = "abcdef"[i : i+1]
	}

	expr, err := ParseExpr(expression, names)
	require.NoError(t, err)
	require.True(t, expr.IsValid(), "parse %q", expression)

	result, status := expr.Eval(params)
	require.Equal(t, EvalSuccess, status, "eval %q", expression)

	return result
}
