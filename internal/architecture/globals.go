// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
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
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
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
		if !ast.IsGenerated(f) {
			collectGlobals(names, path.Dir(file), f)
		}

		return nil
	})

	return names, err
}

func collectGlobals(names map[string]bool, dir string, f *ast.File) {
	for _, decl := range f.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}

		for _, spec := range group.Specs {
			v := spec.(*ast.ValueSpec)

			_, reason, _ := strings.Cut(group.Doc.Text()+v.Doc.Text()+v.Comment.Text(), "shared:")
			for _, id := range v.Names {
				if id.Name != "_" {
					names[dir+"."+id.Name] = strings.TrimSpace(reason) != ""
				}
			}
		}
	}
}
