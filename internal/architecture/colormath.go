// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func colorMath(file *ast.File, report func(token.Pos, string)) {
	for node := range ast.Preorder(file) {
		switch n := node.(type) {
		case *ast.FuncType:
			if colorTransform(n) {
				report(n.Pos(), "color conversion helper")
			}
		case *ast.CompositeLit:
			if n.Type != nil && colorLiteral(n.Type) && colorArithmetic(n) {
				report(n.Pos(), "channel arithmetic or packed color conversion")
			}
		case *ast.BinaryExpr:
			if (n.Op == token.OR || n.Op == token.ADD) && rgbChannels(n) {
				report(n.Pos(), "RGB arithmetic or packing")
			}
		case *ast.AssignStmt:
			if len(n.Lhs) == 3 && rgbChannels(n) {
				report(n.Pos(), "RGB assignment")
			}

			if alphaScale(n) {
				report(n.Pos(), "opacity scaling")
			}
		case *ast.FuncDecl:
			if pos := channelInterpolation(n); pos.IsValid() {
				report(pos, "RGBA interpolation")
			}
		}
	}
}

func colorLiteral(expr ast.Expr) bool {
	switch types.ExprString(expr) {
	case "color.NRGBA", "colors.Color", "[4]float32", "[3]float32":
		return true
	}

	return false
}

func colorTransform(fn *ast.FuncType) bool {
	if fn.Results.NumFields() == 0 || fn.Params.NumFields() != 3 {
		return false
	}

	var channels strings.Builder

	for _, field := range fn.Params.List {
		for _, name := range field.Names {
			channels.WriteString(name.Name)
		}
	}

	switch strings.ToLower(channels.String()) {
	case "rgb", "redgreenblue", "hsv", "hsl":
		if fn.Results.NumFields() != 1 {
			return fn.Results.NumFields() == 3
		}

		out := fn.Results.List[0].Type
		switch types.ExprString(out) {
		case "float32", "float64", "uint32", "uint8", "int":
			return true
		}

		return colorLiteral(out)
	}

	return false
}

func alphaScale(n *ast.AssignStmt) bool {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return false
	}

	lhs, ok := n.Lhs[0].(*ast.SelectorExpr)
	if !ok || lhs.Sel.Name != "A" {
		return false
	}

	if n.Tok == token.MUL_ASSIGN || n.Tok == token.QUO_ASSIGN {
		return true
	}

	for child := range ast.Preorder(n.Rhs[0]) {
		if op, ok := child.(*ast.BinaryExpr); ok && (op.Op == token.MUL || op.Op == token.QUO) {
			for expr := range ast.Preorder(op) {
				if sel, ok := expr.(*ast.SelectorExpr); ok && types.ExprString(sel) == types.ExprString(lhs) {
					return true
				}
			}
		}
	}

	return false
}

func channelInterpolation(fn *ast.FuncDecl) token.Pos {
	var (
		pos          token.Pos
		colorContext bool
	)

	for node := range ast.Preorder(fn) {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			switch n.Sel.Name {
			case "Color", "RGBA", "RGBAAlpha", "ParseHex":
				colorContext = colorContext || types.ExprString(n.X) == "colors"
			}
		case *ast.AssignStmt:
			if indexedMix(n) {
				pos = n.Pos()
			}
		}
	}

	if colorContext {
		return pos
	}

	return token.NoPos
}

func indexedMix(assign *ast.AssignStmt) bool {
	if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return false
	}

	dst, ok := assign.Lhs[0].(*ast.IndexExpr)
	if !ok {
		return false
	}

	ops := map[token.Token]bool{}
	count := 0

	for child := range ast.Preorder(assign.Rhs[0]) {
		switch expr := child.(type) {
		case *ast.BinaryExpr:
			ops[expr.Op] = true
		case *ast.IndexExpr:
			if types.ExprString(expr.Index) == types.ExprString(dst.Index) {
				count++
			}
		}
	}

	return count >= 3 && ops[token.ADD] && ops[token.SUB] && ops[token.MUL]
}

func rgbChannels(node ast.Node) bool {
	var r, g, b bool

	for child := range ast.Preorder(node) {
		if sel, ok := child.(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "R":
				r = true
			case "G":
				g = true
			case "B":
				b = true
			}
		}
	}

	return r && g && b
}

func colorArithmetic(lit *ast.CompositeLit) bool {
	for child := range ast.Preorder(lit) {
		if expr, ok := child.(*ast.BinaryExpr); ok && expr.Op == token.SHR {
			return true
		}
	}

	return rgbChannels(lit)
}
