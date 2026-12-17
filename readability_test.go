// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFunctionLayout(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != "." && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata") {
				return fs.SkipDir
			}

			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}

		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil || ast.IsGenerated(file) {
			return err
		}

		checkDeclarations(t, files, file)
		checkBlocks(t, files, file, !strings.HasSuffix(name, "_test.go"))

		return nil
	})
	require.NoError(t, err)
}

func checkDeclarations(t *testing.T, files *token.FileSet, file *ast.File) {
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
			t.Errorf("%s: add a blank line before %s", files.Position(start), fn.Name)
		}

		lastEnd = files.Position(fn.End()).Line
		if fn.Body != nil && len(fn.Body.List) > 0 && files.Position(fn.Body.Lbrace).Line == lastEnd {
			t.Errorf("%s: expand the body of %s", files.Position(fn.Pos()), fn.Name)
		}
	}
}

func checkBlocks(t *testing.T, files *token.FileSet, file *ast.File, checkDensity bool) {
	for node := range ast.Preorder(file) {
		switch block := node.(type) {
		case *ast.BlockStmt:
			checkStatements(t, files, block.List, checkDensity)
		case *ast.CaseClause:
			checkStatements(t, files, block.Body, checkDensity)
		case *ast.CommClause:
			checkStatements(t, files, block.Body, checkDensity)
		case *ast.IfStmt:
			if checkDensity && predicateCount(block.Cond) > 4 {
				t.Errorf("%s: name related conditions or use a guard clause", files.Position(block.Pos()))
			}
		}
	}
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

func checkStatements(t *testing.T, files *token.FileSet, statements []ast.Stmt, checkDensity bool) {
	var lastEnd, run int

	for _, stmt := range statements {
		start := files.Position(stmt.Pos())
		if start.Line == lastEnd {
			t.Errorf("%s: put each statement on its own line", start)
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
		if checkDensity && run == 10 {
			t.Errorf("%s: separate unrelated statements with a blank line", start)
		}
	}
}
