// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"strings"
)

func globals(tree fs.FS) (map[string]bool, error) {
	names := make(map[string]bool)
	files := token.NewFileSet()
	err := fs.WalkDir(tree, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			skip := strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules" ||
				d.Name() == "testdata"
			if file != "." && skip {
				return fs.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(file, ".go") {
			return nil
		}

		src, err := fs.ReadFile(tree, file)
		if err != nil {
			return err
		}

		f, err := parser.ParseFile(files, file, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}

		collectGlobals(names, file, f)

		return nil
	})

	return names, err
}

func collectGlobals(names map[string]bool, file string, f *ast.File) {
	for _, decl := range f.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}

		for _, spec := range group.Specs {
			v := spec.(*ast.ValueSpec)

			_, reason, _ := strings.Cut(group.Doc.Text()+v.Doc.Text()+v.Comment.Text(), "shared:")
			for i, id := range v.Names {
				if id.Name != "_" {
					names[file+":"+id.Name] = strings.TrimSpace(reason) != "" && allowedGlobal(file, v, i)
				}
			}
		}
	}
}

func allowedGlobal(file string, v *ast.ValueSpec, i int) bool {
	if !strings.HasPrefix(file, "anim/") && !strings.HasPrefix(file, "widgets/") {
		return true
	}

	if strings.HasSuffix(file, "_test.go") {
		return true
	}

	if i >= len(v.Values) {
		return false
	}

	switch init := v.Values[i].(type) {
	case *ast.CompositeLit:
		switch init.Type.(type) {
		case *ast.ArrayType, *ast.MapType:
			return len(init.Elts) > 0
		}
	case *ast.CallExpr:
		return ast.IsExported(v.Names[i].Name) && types.ExprString(init.Fun) == "errors.New"
	}

	return false
}
