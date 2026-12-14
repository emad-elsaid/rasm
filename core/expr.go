// The pylike expression evaluator: Blender's number-field math
// ("2*pi", "90/4", "a if b else c", chained comparisons).
// Faithful port of upstream core/intern/expr_pylike_eval.cc and
// BLI_expr_pylike_eval.h.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// EvalStatus is eExprPyLike_EvalStatus.
type EvalStatus int

const (
	EvalSuccess    EvalStatus = iota
	EvalDivByZero             // result still set, may be an infinity
	EvalMathError             // result still set, may be NaN
	EvalInvalid               // parse failure; result is 0
	EvalFatalError            // internal sanity failure; result is 0
)

// exprFE carries the emulated floating-point exception flags, as the C
// build (BUI_EMULATED_FENV) does: NaN produced from finite arguments is
// INVALID, infinity from finite ones (1/0, log(0), even the overflow of
// exp(1000), where hardware flags would not) is DIVBYZERO.
type exprFE struct{ flags int }

const (
	feDivByZero = 1
	feInvalid   = 2
	feOverflow  = 4
	feAllExcept = 3
)

func (fe *exprFE) clear()         { fe.flags = 0 }
func (fe *exprFE) test(f int) int { return fe.flags & f }

// note flags the result of one operation over its arguments.
func (fe *exprFE) note(result float64, args ...float64) {
	if math.IsNaN(result) {
		for _, a := range args {
			if math.IsNaN(a) {
				return
			}
		}
		fe.flags |= feInvalid
	} else if math.IsInf(result, 0) {
		for _, a := range args {
			if math.IsNaN(a) || math.IsInf(a, 0) {
				return
			}
		}
		fe.flags |= feOverflow // Linux hardware flags report overflow, not divzero
	}
}

// The op functions; fe is the flag state the C notes through.

func opNegate(_ *exprFE, arg float64) float64 { return -arg }

func opMul(_ *exprFE, a, b float64) float64 { return a * b }

func opDiv(fe *exprFE, a, b float64) float64 {
	if b == 0 && a != 0 {
		fe.flags |= feDivByZero
	}
	return a / b
}

func opAdd(_ *exprFE, a, b float64) float64 { return a + b }

func opSub(_ *exprFE, a, b float64) float64 { return a - b }

func opPow(fe *exprFE, a, b float64) float64 {
	if a == 0 && b < 0 {
		fe.flags |= feDivByZero
	}
	return math.Pow(a, b)
}

func opFloorDiv(fe *exprFE, a, b float64) float64 {
	if b == 0 && a != 0 {
		fe.flags |= feDivByZero
	}
	return math.Floor(a / b)
}

func opMod(fe *exprFE, a, b float64) float64 {
	if b == 0 {
		fe.flags |= feDivByZero
		return a / b
	}
	return math.Mod(a, b)
}

func opRadians(_ *exprFE, arg float64) float64 { return arg * math.Pi / 180 }

func opDegrees(_ *exprFE, arg float64) float64 { return arg * 180 / math.Pi }

func opLog(fe *exprFE, a float64) float64 {
	if a == 0 {
		fe.flags |= feDivByZero
	}
	return math.Log(a)
}

func opLog2(fe *exprFE, a, b float64) float64 {
	// each step is noted: log(1, 0) is 0 / -inf, a finite zero that
	// hides the infinity of log(0) otherwise
	if a == 0 || b == 0 {
		fe.flags |= feDivByZero // log(0)
	}
	la, lb := math.Log(a), math.Log(b)
	fe.note(la, a)
	fe.note(lb, b)
	result := la / lb
	fe.note(result, la, lb)
	return result
}

func opLerp(_ *exprFE, a, b, x float64) float64 { return a*(1-x) + b*x }

func opClamp(_ *exprFE, arg float64) float64 { return clamp(arg, 0, 1) }

func opClamp3(_ *exprFE, arg, minv, maxv float64) float64 { return clamp(arg, minv, maxv) }

func opSmoothstep(fe *exprFE, a, b, x float64) float64 {
	tNum, tDen := x-a, b-a
	if tDen == 0 {
		fe.flags |= feDivByZero
	}
	t := tNum / tDen
	// the division by zero of smoothstep(0, 0, 1) is noted before the
	// clamp hides it
	fe.note(t, tNum, tDen)
	t = clamp(t, 0, 1)
	return t * t * (3 - 2*t)
}

func opNot(_ *exprFE, a float64) float64 {
	if a != 0 {
		return 0
	}
	return 1
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func opEq(_ *exprFE, a, b float64) float64 { return b2f(a == b) }
func opNe(_ *exprFE, a, b float64) float64 { return b2f(a != b) }
func opLt(_ *exprFE, a, b float64) float64 { return b2f(a < b) }
func opLe(_ *exprFE, a, b float64) float64 { return b2f(a <= b) }
func opGt(_ *exprFE, a, b float64) float64 { return b2f(a > b) }
func opGe(_ *exprFE, a, b float64) float64 { return b2f(a >= b) }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

type (
	unaryOp   func(*exprFE, float64) float64
	binaryOp  func(*exprFE, float64, float64) float64
	ternaryOp func(*exprFE, float64, float64, float64) float64
)

// exprFunc is one call signature for all arities (C uses a variant).
type exprFunc func(*exprFE, ...float64) float64

func wrap1(f unaryOp) exprFunc {
	return func(fe *exprFE, args ...float64) float64 { return f(fe, args[0]) }
}

func wrap2(f binaryOp) exprFunc {
	return func(fe *exprFE, args ...float64) float64 { return f(fe, args[0], args[1]) }
}

func wrap3(f ternaryOp) exprFunc {
	return func(fe *exprFE, args ...float64) float64 { return f(fe, args[0], args[1], args[2]) }
}

type builtinOp struct {
	name  string
	arity int
	fn    exprFunc
}

var builtinConsts = []struct {
	name  string
	value float64
}{
	{"pi", math.Pi},
	{"e", math.E},
	{"tau", 2 * math.Pi},
	{"True", 1},
	{"False", 0},
}

var builtinOps = []builtinOp{
	{name: "radians", arity: 1, fn: wrap1(opRadians)},
	{name: "degrees", arity: 1, fn: wrap1(opDegrees)},
	{name: "abs", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Abs(a) })},
	{name: "fabs", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Abs(a) })},
	{name: "floor", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Floor(a) })},
	{name: "ceil", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Ceil(a) })},
	{name: "trunc", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Trunc(a) })},
	{name: "round", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Round(a) })},
	{name: "int", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Trunc(a) })},
	{name: "sin", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Sin(a) })},
	{name: "cos", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Cos(a) })},
	{name: "tan", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Tan(a) })},
	{name: "asin", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Asin(a) })},
	{name: "acos", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Acos(a) })},
	{name: "atan", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Atan(a) })},
	{name: "atan2", arity: 2, fn: wrap2(func(_ *exprFE, a, b float64) float64 { return math.Atan2(a, b) })},
	{name: "exp", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Exp(a) })},
	{name: "log", arity: 1, fn: wrap1(opLog)},
	{name: "log", arity: 2, fn: wrap2(opLog2)},
	{name: "sqrt", arity: 1, fn: wrap1(func(_ *exprFE, a float64) float64 { return math.Sqrt(a) })},
	{name: "pow", arity: 2, fn: wrap2(opPow)},
	{name: "fmod", arity: 2, fn: wrap2(func(_ *exprFE, a, b float64) float64 { return math.Mod(a, b) })},
	{name: "lerp", arity: 3, fn: wrap3(opLerp)},
	{name: "clamp", arity: 1, fn: wrap1(opClamp)},
	{name: "clamp", arity: 3, fn: wrap3(opClamp3)},
	{name: "smoothstep", arity: 3, fn: wrap3(opSmoothstep)},
}

var (
	negateDef   = builtinOp{arity: 1, fn: wrap1(opNegate)}
	notDef      = builtinOp{arity: 1, fn: wrap1(opNot)}
	powDef      = builtinOp{arity: 2, fn: wrap2(opPow)}
	mulDef      = builtinOp{arity: 2, fn: wrap2(opMul)}
	divDef      = builtinOp{arity: 2, fn: wrap2(opDiv)}
	floorDivDef = builtinOp{arity: 2, fn: wrap2(opFloorDiv)}
	modDef      = builtinOp{arity: 2, fn: wrap2(opMod)}
	addDef      = builtinOp{arity: 2, fn: wrap2(opAdd)}
	subDef      = builtinOp{arity: 2, fn: wrap2(opSub)}
)

var (
	cmpEqF = wrap2(opEq)
	cmpNeF = wrap2(opNe)
	cmpGtF = wrap2(opGt)
	cmpGeF = wrap2(opGe)
	cmpLtF = wrap2(opLt)
	cmpLeF = wrap2(opLe)
)

func cmpFunc(token exprToken) exprFunc {
	switch token {
	case tokenEQ:
		return cmpEqF
	case tokenNE:
		return cmpNeF
	case '>':
		return cmpGtF
	case tokenGE:
		return cmpGeF
	case '<':
		return cmpLtF
	case tokenLE:
		return cmpLeF
	default:
		return nil
	}
}

// opCode is one compiled instruction kind.
type opCode int

const (
	opConst     opCode = iota // push dval
	opFunc1                   // func1(a)
	opFunc2                   // func2(a, b)
	opFunc3                   // func3(a, b, c)
	opParameter               // push params[ival]
	opMin                     // ival inputs -> min
	opMax                     // ival inputs -> max
	opJmp                     // pc += jmpOffset
	opJmpElse                 // pop; jump if zero
	opJmpOr                   // jump if nonzero, or pop
	opJmpAnd                  // jump if zero, or pop
	opCmpChain                // comparison chaining
)

// exprOp is one instruction; C packs one union, Go keeps all fields.
type exprOp struct {
	opcode    opCode
	jmpOffset int
	ival      int
	dval      float64
	fn        exprFunc
}

// ErrInvalidExpression is returned by ParseExpr for text it cannot parse.
var ErrInvalidExpression = errors.New("invalid expression")

// ParseError is a parse failure with the byte offset where it stopped.
type ParseError struct {
	Input  string
	Offset int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%s at offset %d: %q", ErrInvalidExpression, e.Offset, e.Input)
}

func (e *ParseError) Unwrap() error { return ErrInvalidExpression }

// Expr is a parsed pylike expression (ExprPyLike_Parsed).
type Expr struct {
	ops      []exprOp
	maxStack int
}

// IsValid reports a parse worth evaluating.
func (e *Expr) IsValid() bool { return e != nil && len(e.ops) > 0 }

// IsConstant reports an expression that always evaluates the same.
func (e *Expr) IsConstant() bool {
	return e != nil && len(e.ops) == 1 && e.ops[0].opcode == opConst
}

// IsUsingParam reports whether the parameter index is referenced.
func (e *Expr) IsUsingParam(index int) bool {
	if e == nil {
		return false
	}
	for i := range e.ops {
		if e.ops[i].opcode == opParameter && e.ops[i].ival == index {
			return true
		}
	}
	return false
}

// Eval runs the compiled stack machine with the given parameters.
func (e *Expr) Eval(paramValues []float64) (result float64, status EvalStatus) {
	if !e.IsValid() {
		return 0, EvalInvalid
	}
	if e.maxStack <= 0 || e.maxStack > 1000 {
		return 0, EvalFatalError
	}
	var buf [32]float64
	var stack []float64
	if e.maxStack <= len(buf) {
		stack = buf[:e.maxStack]
	} else {
		stack = make([]float64, e.maxStack)
	}
	fe := &exprFE{}
	fe.clear()
	sp, pc := 0, 0
	for pc >= 0 && pc < len(e.ops) {
		op := &e.ops[pc]
		switch op.opcode {
		case opConst:
			if sp >= e.maxStack {
				return 0, EvalFatalError
			}
			stack[sp] = op.dval
			sp++
		case opParameter:
			if sp >= e.maxStack || op.ival >= len(paramValues) {
				return 0, EvalFatalError
			}
			stack[sp] = paramValues[op.ival]
			sp++
		case opFunc1:
			if sp < 1 {
				return 0, EvalFatalError
			}
			res := op.fn(fe, stack[sp-1])
			fe.note(res, stack[sp-1])
			stack[sp-1] = res
		case opFunc2:
			if sp < 2 {
				return 0, EvalFatalError
			}
			res := op.fn(fe, stack[sp-2], stack[sp-1])
			fe.note(res, stack[sp-2], stack[sp-1])
			stack[sp-2] = res
			sp--
		case opFunc3:
			if sp < 3 {
				return 0, EvalFatalError
			}
			res := op.fn(fe, stack[sp-3], stack[sp-2], stack[sp-1])
			fe.note(res, stack[sp-3], stack[sp-2], stack[sp-1])
			stack[sp-3] = res
			sp -= 2
		case opMin, opMax:
			if sp < op.ival {
				return 0, EvalFatalError
			}
			for j := 1; j < op.ival; j, sp = j+1, sp-1 {
				// C CLAMP_MAX / CLAMP_MIN macros: ordered comparisons,
				// so a NaN second operand or a signed zero keeps the first
				if op.opcode == opMin {
					if stack[sp-2] > stack[sp-1] {
						stack[sp-2] = stack[sp-1]
					}
				} else {
					if stack[sp-2] < stack[sp-1] {
						stack[sp-2] = stack[sp-1]
					}
				}
			}
		case opJmp:
			pc += op.jmpOffset
		case opJmpElse:
			if sp < 1 {
				return 0, EvalFatalError
			}
			sp--
			if stack[sp] == 0 {
				pc += op.jmpOffset
			}
		case opJmpOr, opJmpAnd:
			if sp < 1 {
				return 0, EvalFatalError
			}
			// OR keeps a truthy value and jumps; AND keeps a falsy one
			jumpIfZero := op.opcode == opJmpAnd
			if (stack[sp-1] == 0) == jumpIfZero {
				pc += op.jmpOffset
			} else {
				sp--
			}
		case opCmpChain:
			if sp < 2 {
				return 0, EvalFatalError
			}
			// if the comparison fails, return 0 and jump to the end;
			// otherwise keep b and proceed
			if op.fn(fe, stack[sp-2], stack[sp-1]) == 0 {
				stack[sp-2] = 0
				pc += op.jmpOffset
			} else {
				stack[sp-2] = stack[sp-1]
			}
			sp--
		default:
			return 0, EvalFatalError
		}
		pc++
	}
	if sp != 1 || pc != len(e.ops) {
		return 0, EvalFatalError
	}
	result = stack[0]
	if flags := fe.test(feDivByZero | feInvalid); flags != 0 {
		if flags&feInvalid != 0 {
			return result, EvalMathError
		}
		return result, EvalDivByZero
	}
	return result, EvalSuccess
}

// Tokens: simple ones are their own character, specials are packed.
type exprToken int

const (
	tokenID       exprToken = 'I'<<8 | 'D'
	tokenNumber   exprToken = '0'<<8 | '0'
	tokenGE       exprToken = '>'<<8 | '='
	tokenLE       exprToken = '<'<<8 | '='
	tokenNE       exprToken = '!'<<8 | '='
	tokenEQ       exprToken = '='<<8 | '='
	tokenAND      exprToken = 'A'<<8 | 'N'
	tokenOR       exprToken = 'O'<<8 | 'R'
	tokenNOT      exprToken = 'N'<<8 | 'O'
	tokenIF       exprToken = 'I'<<8 | 'F'
	tokenELSE     exprToken = 'E'<<8 | 'L'
	tokenPow      exprToken = '*'<<8 | '*'
	tokenFloorDiv exprToken = '/'<<8 | '/'
)

const tokenEqCharacters = "!=><"
const tokenCharacters = "~`!@#$%^&*+-=/\\?:;<>(){}[]|.,\"'"

var exprKeywords = []struct {
	name  string
	token exprToken
}{
	{"and", tokenAND},
	{"or", tokenOR},
	{"not", tokenNOT},
	{"if", tokenIF},
	{"else", tokenELSE},
}

// exprParseState is the parser state (ExprParseState).
type exprParseState struct {
	paramNames []string

	expr string
	cur  int

	token    exprToken
	tokenbuf strings.Builder
	tokenval float64

	lastJmp int
	ops     []exprOp

	stackPtr int
	maxStack int
	depth    int
}

func (s *exprParseState) peek(off int) byte {
	if s.cur+off < len(s.expr) {
		return s.expr[s.cur+off]
	}
	return 0
}

func (s *exprParseState) peekRune() (rune, int) {
	if s.cur >= len(s.expr) {
		return 0, 0
	}
	return utf8.DecodeRuneInString(s.expr[s.cur:])
}

// addOp appends an instruction and tracks stack usage.
func (s *exprParseState) addOp(code opCode, stackDelta int) *exprOp {
	s.stackPtr += stackDelta
	s.stackPtr = max(s.stackPtr, 0)
	s.maxStack = max(s.maxStack, s.stackPtr)
	s.ops = append(s.ops, exprOp{opcode: code})
	return &s.ops[len(s.ops)-1]
}

// addJump appends a jump and returns its marker for setJump.
func (s *exprParseState) addJump(code opCode) int {
	s.addOp(code, -1)
	s.lastJmp = len(s.ops)
	return s.lastJmp
}

// setJump aims a previously added jump at the current end.
func (s *exprParseState) setJump(jump int) {
	s.lastJmp = len(s.ops)
	s.ops[jump-1].jmpOffset = len(s.ops) - jump
}

// addFunc appends a function call, folding when its arguments are
// constants and no jump barrier stands between them.
func (s *exprParseState) addFunc(f *builtinOp) bool {
	prev := len(s.ops)
	jmpGap := len(s.ops) - s.lastJmp

	fe := &exprFE{}
	fe.clear()

	switch f.arity {
	case 1:
		if jmpGap >= 1 && prev >= 1 && s.ops[prev-1].opcode == opConst {
			result := f.fn(fe, s.ops[prev-1].dval)
			fe.note(result, s.ops[prev-1].dval)
			if fe.test(feAllExcept) == 0 {
				s.ops[prev-1].dval = result
				return true
			}
		}
		s.addOp(opFunc1, 0).fn = f.fn
	case 2:
		if jmpGap >= 2 && prev >= 2 && s.ops[prev-2].opcode == opConst && s.ops[prev-1].opcode == opConst {
			result := f.fn(fe, s.ops[prev-2].dval, s.ops[prev-1].dval)
			fe.note(result, s.ops[prev-2].dval, s.ops[prev-1].dval)
			if fe.test(feAllExcept) == 0 {
				s.ops[prev-2].dval = result
				s.ops = s.ops[:len(s.ops)-1]
				s.stackPtr--
				return true
			}
		}
		s.addOp(opFunc2, -1).fn = f.fn
	case 3:
		if jmpGap >= 3 && prev >= 3 && s.ops[prev-3].opcode == opConst &&
			s.ops[prev-2].opcode == opConst && s.ops[prev-1].opcode == opConst {
			result := f.fn(fe, s.ops[prev-3].dval, s.ops[prev-2].dval, s.ops[prev-1].dval)
			fe.note(result, s.ops[prev-3].dval, s.ops[prev-2].dval, s.ops[prev-1].dval)
			if fe.test(feAllExcept) == 0 {
				s.ops[prev-3].dval = result
				s.ops = s.ops[:len(s.ops)-2]
				s.stackPtr -= 2
				return true
			}
		}
		s.addOp(opFunc3, -2).fn = f.fn
	default:
		return false
	}
	return true
}

func isExprIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func isExprIdentContinue(r rune) bool {
	return isExprIdentStart(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func isExprDigit(c byte) bool { return c >= '0' && c <= '9' }

// nextToken extracts the next token from the raw characters.
func (s *exprParseState) nextToken() bool {
	// skip white-space
	for s.cur < len(s.expr) {
		r, size := s.peekRune()
		if size == 1 && r == utf8.RuneError {
			break
		}
		if !unicode.IsSpace(r) {
			break
		}
		s.cur += size
	}

	// end of string
	if s.cur >= len(s.expr) {
		s.token = 0
		return true
	}
	c := s.expr[s.cur]

	// floating point numbers; leading zeros are allowed, as typed into
	// number fields ("05" is 5)
	if isExprDigit(c) || (c == '.' && isExprDigit(s.peek(1))) {
		s.tokenbuf.Reset()
		for s.cur < len(s.expr) && isExprDigit(s.expr[s.cur]) {
			s.tokenbuf.WriteByte(s.expr[s.cur])
			s.cur++
		}
		if s.cur < len(s.expr) && s.expr[s.cur] == '.' {
			s.tokenbuf.WriteByte('.')
			s.cur++
			for s.cur < len(s.expr) && isExprDigit(s.expr[s.cur]) {
				s.tokenbuf.WriteByte(s.expr[s.cur])
				s.cur++
			}
		}
		if s.cur < len(s.expr) && (s.expr[s.cur] == 'e' || s.expr[s.cur] == 'E') {
			s.tokenbuf.WriteByte(s.expr[s.cur])
			s.cur++
			if s.cur < len(s.expr) && (s.expr[s.cur] == '+' || s.expr[s.cur] == '-') {
				s.tokenbuf.WriteByte(s.expr[s.cur])
				s.cur++
			}
			if s.cur >= len(s.expr) || !isExprDigit(s.expr[s.cur]) {
				return false
			}
			for s.cur < len(s.expr) && isExprDigit(s.expr[s.cur]) {
				s.tokenbuf.WriteByte(s.expr[s.cur])
				s.cur++
			}
		}
		tok := s.tokenbuf.String()
		val, err := strconv.ParseFloat(tok, 64)
		if err != nil {
			// overflow is ±Inf with ErrRange, as strtod's HUGE_VAL
			if ne, ok := err.(*strconv.NumError); !ok || ne.Err != strconv.ErrRange {
				return false
			}
		}
		s.token = tokenNumber
		s.tokenval = val
		return true
	}

	// ** and //
	if (c == '*' && s.peek(1) == '*') || (c == '/' && s.peek(1) == '/') {
		s.token = exprToken(c)<<8 | exprToken(s.peek(1))
		s.cur += 2
		return true
	}

	// ?= tokens
	if s.cur+1 < len(s.expr) && s.expr[s.cur+1] == '=' && strings.IndexByte(tokenEqCharacters, c) >= 0 {
		s.token = exprToken(c)<<8 | '='
		s.cur += 2
		return true
	}

	// special characters
	if strings.IndexByte(tokenCharacters, c) >= 0 {
		s.token = exprToken(c)
		s.cur++
		return true
	}

	// identifiers
	if r, size := s.peekRune(); size > 0 && (size != 1 || r != utf8.RuneError) && isExprIdentStart(r) {
		start := s.cur
		s.cur += size
		for s.cur < len(s.expr) {
			r, size = s.peekRune()
			if size == 1 && r == utf8.RuneError || !isExprIdentContinue(r) {
				break
			}
			s.cur += size
		}
		name := s.expr[start:s.cur]
		s.tokenbuf.Reset()
		s.tokenbuf.WriteString(name)
		for _, kw := range exprKeywords {
			if name == kw.name {
				s.token = kw.token
				return true
			}
		}
		s.token = tokenID
		return true
	}

	return false
}

// functionArgs parses a parenthesized, comma-separated argument list.
func (s *exprParseState) functionArgs() int {
	if !s.nextToken() || s.token != '(' || !s.nextToken() {
		return -1
	}
	argCount := 0
	for {
		if !s.parseExpr() {
			return -1
		}
		argCount++
		switch s.token {
		case ',':
			if !s.nextToken() {
				return -1
			}
		case ')':
			if !s.nextToken() {
				return -1
			}
			return argCount
		default:
			return -1
		}
	}
}

// atom is C's parse_atom: the operand, with the power operator over it
// (binds tighter than a unary minus on its left: -2**2 = -4).
func (s *exprParseState) atom() bool {
	s.depth++
	if s.depth > 1024 {
		return false
	}
	defer func() { s.depth-- }()
	switch s.token {
	case '+':
		return s.nextToken() && s.unary()
	case '-':
		if !s.nextToken() || !s.unary() {
			return false
		}
		return s.addFunc(&negateDef)
	case '(':
		return s.nextToken() && s.parseExpr() && s.token == ')' && s.nextToken()
	case tokenNumber:
		s.addOp(opConst, 1).dval = s.tokenval
		return s.nextToken()
	case tokenID:
		name := s.tokenbuf.String()
		// parameters: reverse order so the last duplicate name wins
		for i := len(s.paramNames) - 1; i >= 0; i-- {
			if name == s.paramNames[i] {
				s.addOp(opParameter, 1).ival = i
				return s.nextToken()
			}
		}
		// builtin constants
		for i := range builtinConsts {
			if name == builtinConsts[i].name {
				s.addOp(opConst, 1).dval = builtinConsts[i].value
				return s.nextToken()
			}
		}
		// builtin functions, other arities of the same name follow
		for i := range builtinOps {
			if name == builtinOps[i].name {
				args := s.functionArgs()
				if args != builtinOps[i].arity {
					for j := i + 1; j < len(builtinOps); j++ {
						if builtinOps[j].arity == args && builtinOps[j].name == builtinOps[i].name {
							i = j
							break
						}
					}
				}
				if i >= len(builtinOps) || builtinOps[i].arity != args {
					return false
				}
				return s.addFunc(&builtinOps[i])
			}
		}
		// min and max take any positive count
		if name == "min" || name == "max" {
			count := s.functionArgs()
			if count <= 0 {
				return false
			}
			code := opMin
			if name == "max" {
				code = opMax
			}
			s.addOp(code, 1-count).ival = count
			return true
		}
		return false
	default:
		return false
	}
}

func (s *exprParseState) unary() bool {
	s.depth++
	if s.depth > 1024 {
		return false
	}
	defer func() { s.depth-- }()
	if s.token == '+' || s.token == '-' {
		return s.atom()
	}
	if !s.atom() {
		return false
	}
	if s.token == tokenPow || s.token == '^' {
		if !s.nextToken() || !s.unary() {
			return false
		}
		return s.addFunc(&powDef)
	}
	return true
}

func (s *exprParseState) mul() bool {
	if !s.unary() {
		return false
	}
	for {
		switch s.token {
		case '*':
			if !s.nextToken() || !s.unary() {
				return false
			}
			if !s.addFunc(&mulDef) {
				return false
			}
		case '/':
			if !s.nextToken() || !s.unary() {
				return false
			}
			if !s.addFunc(&divDef) {
				return false
			}
		case tokenFloorDiv:
			if !s.nextToken() || !s.unary() {
				return false
			}
			if !s.addFunc(&floorDivDef) {
				return false
			}
		case '%':
			if !s.nextToken() || !s.unary() {
				return false
			}
			if !s.addFunc(&modDef) {
				return false
			}
		default:
			return true
		}
	}
}

func (s *exprParseState) add() bool {
	if !s.mul() {
		return false
	}
	for {
		switch s.token {
		case '+':
			if !s.nextToken() || !s.mul() {
				return false
			}
			if !s.addFunc(&addDef) {
				return false
			}
		case '-':
			if !s.nextToken() || !s.mul() {
				return false
			}
			if !s.addFunc(&subDef) {
				return false
			}
		default:
			return true
		}
	}
}

func (s *exprParseState) cmpChain(curFunc exprFunc) bool {
	s.depth++
	if s.depth > 1024 {
		return false
	}
	defer func() { s.depth-- }()
	nextFunc := cmpFunc(s.token)
	if nextFunc != nil {
		s.addOp(opCmpChain, -1).fn = curFunc
		s.lastJmp = len(s.ops)
		jump := s.lastJmp
		if !s.nextToken() || !s.add() {
			return false
		}
		if !s.cmpChain(nextFunc) {
			return false
		}
		s.setJump(jump)
	} else if !s.addFunc(&builtinOp{arity: 2, fn: curFunc}) {
		return false
	}
	return true
}

func (s *exprParseState) cmp() bool {
	if !s.add() {
		return false
	}
	f := cmpFunc(s.token)
	if f != nil {
		if !s.nextToken() || !s.add() {
			return false
		}
		return s.cmpChain(f)
	}
	return true
}

func (s *exprParseState) not() bool {
	s.depth++
	if s.depth > 1024 {
		return false
	}
	defer func() { s.depth-- }()
	if s.token == tokenNOT {
		if !s.nextToken() || !s.not() {
			return false
		}
		return s.addFunc(&notDef)
	}
	return s.cmp()
}

func (s *exprParseState) and() bool {
	if !s.not() {
		return false
	}
	if s.token == tokenAND {
		jump := s.addJump(opJmpAnd)
		if !s.nextToken() || !s.and() {
			return false
		}
		s.setJump(jump)
	}
	return true
}

func (s *exprParseState) or() bool {
	if !s.and() {
		return false
	}
	if s.token == tokenOR {
		jump := s.addJump(opJmpOr)
		if !s.nextToken() || !s.or() {
			return false
		}
		s.setJump(jump)
	}
	return true
}

func (s *exprParseState) parseExpr() bool {
	s.depth++
	if s.depth > 1024 {
		return false
	}
	defer func() { s.depth-- }()
	// temporarily set the constant folding barrier
	prevLastJmp := s.lastJmp
	start := len(s.ops)
	s.lastJmp = start

	if !s.or() {
		return false
	}

	if s.token == tokenIF {
		// a ternary requires the body after the condition, so
		// stash the body opcodes while the condition parses
		body := append([]exprOp(nil), s.ops[start:]...)
		s.ops = s.ops[:start]
		s.lastJmp = start
		s.stackPtr--

		if !s.nextToken() || !s.or() || s.token != tokenELSE || !s.nextToken() {
			return false
		}
		jmpElse := s.addJump(opJmpElse)
		s.ops = append(s.ops, body...)
		s.stackPtr++
		jmpEnd := s.addJump(opJmp)

		s.setJump(jmpElse)
		if !s.parseExpr() {
			return false
		}
		s.setJump(jmpEnd)
	} else if s.lastJmp == start {
		// no actual jumps happened: restore the previous barrier
		s.lastJmp = prevLastJmp
	}
	return true
}

// ParseExpr compiles an expression (BLI_expr_pylike_parse). On failure
// it returns a nil *Expr and a *ParseError; upstream instead returns an
// invalid parsed object, so check the error and treat nil as invalid.
// A nil *Expr is safe to call: IsValid is false and Eval returns
// EvalInvalid. Parameters may repeat: the last one wins.
func ParseExpr(expression string, paramNames []string) (*Expr, error) {
	s := &exprParseState{
		expr:       expression,
		paramNames: paramNames,
	}
	expr := &Expr{}
	if s.nextToken() && s.parseExpr() && s.token == 0 && s.maxStack <= 1000 {
		expr.maxStack = s.maxStack
		expr.ops = s.ops
		return expr, nil
	}
	return nil, &ParseError{Input: expression, Offset: s.cur}
}
