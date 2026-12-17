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

		for node := range ast.Preorder(file) {
			var statements []ast.Stmt

			switch block := node.(type) {
			case *ast.BlockStmt:
				statements = block.List
			case *ast.CaseClause:
				statements = block.Body
			case *ast.CommClause:
				statements = block.Body
			default:
				continue
			}

			for i, stmt := range statements {
				if i > 0 && files.Position(statements[i-1].End()).Line == files.Position(stmt.Pos()).Line {
					t.Errorf("%s: put each statement on its own line", files.Position(stmt.Pos()))
				}
			}
		}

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
		return nil
	})
	require.NoError(t, err)
}
