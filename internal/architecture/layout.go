// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func matchingSourceFiles(path string) (string, bool) {
	stem, ok := strings.CutSuffix(path, "_test.go")

	return strings.TrimSuffix(stem, "_bench") + ".go", ok
}

func matchingStructFiles(path string, systems, arches map[string]bool) string {
	if source, ok := matchingSourceFiles(path); ok {
		path = source
	}

	parts := strings.Split(strings.TrimSuffix(filepath.Base(path), ".go"), "_")
	if len(parts) > 1 && arches[parts[len(parts)-1]] {
		parts = parts[:len(parts)-1]
	}

	if len(parts) > 1 && systems[parts[len(parts)-1]] {
		parts = parts[:len(parts)-1]
	}

	return strings.Join(parts, "")
}

func matchingTestFunctions(fn *ast.FuncDecl) string {
	title := func(name string) string {
		first, size := utf8.DecodeRuneInString(name)

		return string(unicode.ToUpper(first)) + name[size:]
	}
	name := title(fn.Name.Name)

	if fn.Recv != nil {
		for node := range ast.Preorder(fn.Recv.List[0].Type) {
			if id, ok := node.(*ast.Ident); ok {
				return "Test" + title(id.Name) + "_" + name
			}
		}
	}

	return "Test" + name
}

func predicateCount(expr ast.Expr) int {
	count := 1

	for node := range ast.Preorder(expr) {
		if op, ok := node.(*ast.BinaryExpr); ok && (op.Op == token.LAND || op.Op == token.LOR) {
			count++
		}
	}

	return count
}

func checkDeclarations(files *token.FileSet, file *ast.File, report func(string, ...any)) {
	var lastEnd int

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			lastEnd = 0

			continue
		}

		start := fn.Pos()
		if fn.Doc != nil {
			start = fn.Doc.Pos()
		}

		if files.Position(start).Line == lastEnd+1 {
			report("%s: add a blank line before %s", files.Position(start), fn.Name)
		}

		lastEnd = files.Position(fn.End()).Line
		if fn.Body != nil && len(fn.Body.List) > 0 && files.Position(fn.Body.Lbrace).Line == lastEnd {
			report("%s: expand the body of %s", files.Position(fn.Pos()), fn.Name)
		}
	}
}

func basicType(name string) bool {
	obj, ok := types.Universe.Lookup(name).(*types.TypeName)
	if !ok {
		return false
	}

	_, basic := obj.Type().Underlying().(*types.Basic)

	return basic
}

func independentType(spec *ast.TypeSpec) bool {
	if spec.Assign.IsValid() {
		return false
	}

	switch expr := ast.Unparen(spec.Type).(type) {
	case *ast.Ident:
		return basicType(expr.Name)
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		return false
	}

	return true
}

func functionLayout(files *token.FileSet, file *ast.File, report func(string, ...any)) {
	checkDeclarations(files, file, report)

	for node := range ast.Preorder(file) {
		switch block := node.(type) {
		case *ast.TypeSpec:
			if basicType(block.Name.Name) {
				report("%s: do not shadow the built-in type %s", files.Position(block.Pos()), block.Name)
			} else if !independentType(block) {
				report("%s: define %s directly or use the original type", files.Position(block.Pos()), block.Name)
			}
		case *ast.BlockStmt:
			checkStatements(files, block.List, report)
		case *ast.CaseClause:
			checkStatements(files, block.Body, report)
		case *ast.CommClause:
			checkStatements(files, block.Body, report)
		case *ast.IfStmt:
			if predicateCount(block.Cond) > 4 {
				report("%s: name related conditions or use a guard clause", files.Position(block.Pos()))
			}
		}
	}
}

func checkStatements(files *token.FileSet, statements []ast.Stmt, report func(string, ...any)) {
	var lastEnd, run int

	for _, stmt := range statements {
		start := files.Position(stmt.Pos())
		if start.Line == lastEnd {
			report("%s: put each statement on its own line", start)
		}

		if start.Line > lastEnd+1 {
			run = 0
		}

		lastEnd = files.Position(stmt.End()).Line

		switch stmt.(type) {
		case *ast.AssignStmt, *ast.DeclStmt, *ast.IncDecStmt, *ast.ExprStmt:
			run++
		default:
			run = 0
		}

		if run == 10 {
			report("%s: separate unrelated statements with a blank line", start)
		}
	}
}
