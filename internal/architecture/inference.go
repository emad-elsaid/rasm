// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

type imports map[string]*packages.Package

func (m imports) Import(path string) (*types.Package, error) {
	if p := m[path]; p != nil {
		return p.Types, nil
	}

	return nil, fmt.Errorf("unknown import %s", path)
}

func redundantTypeArgs(pkg *packages.Package) []token.Position {
	conf := types.Config{Importer: imports(pkg.Imports), Sizes: pkg.TypesSizes, DisableUnusedImportCheck: true}

	var positions []token.Position

	for _, file := range pkg.Syntax {
		if pkg.ForTest != "" && !strings.HasSuffix(pkg.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		astutil.Apply(file, func(c *astutil.Cursor) bool {
			expr, ok := c.Node().(ast.Expr)
			if !ok || !pkg.TypesInfo.Types[expr].IsValue() {
				return true
			}

			var (
				base, arg ast.Expr
				index     int
			)

			switch n := expr.(type) {
			case *ast.IndexExpr:
				base, arg = n.X, n.Index
			case *ast.IndexListExpr:
				index = len(n.Indices) - 1

				short := *n

				short.Indices = n.Indices[:index]
				base, arg = &short, n.Indices[index]
			default:
				return true
			}

			id := functionName(base)
			if _, ok := pkg.TypesInfo.Instances[id]; !ok {
				return true
			}

			info := types.Info{Instances: map[*ast.Ident]types.Instance{}}

			c.Replace(base)

			checked, err := conf.Check(pkg.PkgPath, pkg.Fset, pkg.Syntax, &info)

			c.Replace(expr)

			args := info.Instances[id].TypeArgs
			if err == nil && index < args.Len() && sameType(pkg.Fset, checked, arg, args.At(index)) {
				positions = append(positions, pkg.Fset.Position(arg.Pos()))
			}

			return true
		}, nil)
	}

	return positions
}

func functionName(expr ast.Expr) *ast.Ident {
	switch n := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return n
	case *ast.SelectorExpr:
		return n.Sel
	case *ast.IndexListExpr:
		return functionName(n.X)
	}

	return nil
}

func sameType(files *token.FileSet, pkg *types.Package, arg ast.Expr, inferred types.Type) bool {
	info := types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	err := types.CheckExpr(files, pkg, arg.Pos(), arg, &info)

	return err == nil && types.Identical(info.TypeOf(arg), inferred)
}
