// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"path/filepath"
)

type method struct {
	receiver string
	name     *ast.Ident
}

func methodFiles(file *ast.File, path string, structs map[string][]string) []method {
	var methods []method

	prefix := filepath.Join(filepath.Dir(path), file.Name.Name) + "."
	ast.Inspect(file, func(node ast.Node) bool {
		switch d := node.(type) {
		case *ast.File, *ast.GenDecl:
			return true
		case *ast.TypeSpec:
			if _, ok := ast.Unparen(d.Type).(*ast.StructType); ok {
				key := prefix + d.Name.Name

				structs[key] = append(structs[key], path)
			}
		case *ast.FuncDecl:
			if d.Recv == nil || len(d.Recv.List) == 0 {
				return false
			}

			for expr := range ast.Preorder(d.Recv.List[0].Type) {
				if id, ok := expr.(*ast.Ident); ok {
					methods = append(methods, method{prefix + id.Name, d.Name})

					break
				}
			}
		}

		return false
	})

	return methods
}
