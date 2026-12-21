// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path"
	"strings"
)

type lookupTable struct {
	name      string
	reference bool
}

func globals(tree fs.FS) (map[string]bool, error) {
	names := make(map[string]bool)
	tables := make(map[string]lookupTable)
	writes := make(map[string]bool)
	aliases := make(map[string]bool)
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

		f, err := parser.ParseFile(files, file, src, parser.ParseComments)
		if err != nil {
			return err
		}

		collectGlobals(names, tables, file, f)
		collectWrites(writes, aliases, file, f)

		return nil
	})

	for key, table := range tables {
		if writes[key] || table.reference && aliases[key] {
			names[table.name] = false
		}
	}

	return names, err
}

func globalRoot(f *ast.File, x ast.Expr) string {
	for {
		switch e := ast.Unparen(x).(type) {
		case *ast.IndexExpr:
			x = e.X
		case *ast.SliceExpr:
			x = e.X
		case *ast.SelectorExpr:
			x = e.X
		case *ast.Ident:
			if e.Obj == nil || e.Obj == f.Scope.Lookup(e.Name) {
				return e.Name
			}

			return ""
		default:
			return ""
		}
	}
}

func aliasSources(node ast.Node) []ast.Expr {
	switch n := node.(type) {
	case *ast.AssignStmt:
		return n.Rhs
	case *ast.ValueSpec:
		return n.Values
	case *ast.ReturnStmt:
		return n.Results
	}

	return nil
}

func mutatedArgument(call *ast.CallExpr) ast.Expr {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || len(call.Args) == 0 {
		return nil
	}

	switch id.Name {
	case "copy", "delete", "clear":
		return call.Args[0]
	}

	return nil
}

func collectWrites(writes, aliases map[string]bool, file string, f *ast.File) {
	prefix := path.Dir(file) + ":" + f.Name.Name + ":"
	write := func(x ast.Expr) {
		if name := globalRoot(f, x); name != "" {
			writes[prefix+name] = true
		}
	}

	for node := range ast.Preorder(f) {
		for _, expr := range aliasSources(node) {
			if id, ok := ast.Unparen(expr).(*ast.Ident); ok && globalRoot(f, id) != "" {
				aliases[prefix+id.Name] = true
			}
		}

		switch n := node.(type) {
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				write(n.Key)
				write(n.Value)
			}
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				continue
			}

			for _, lhs := range n.Lhs {
				write(lhs)
			}
		case *ast.IncDecStmt:
			write(n.X)
		case *ast.SliceExpr:
			write(n.X)
		case *ast.UnaryExpr:
			if index, ok := n.X.(*ast.IndexExpr); ok && n.Op == token.AND {
				write(index.X)
			}
		case *ast.CallExpr:
			write(mutatedArgument(n))
		}
	}
}

func collectGlobals(names map[string]bool, tables map[string]lookupTable, file string, f *ast.File) {
	for _, decl := range f.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}

		for _, spec := range group.Specs {
			v := spec.(*ast.ValueSpec)

			_, reason, _ := strings.Cut(group.Doc.Text()+v.Doc.Text()+v.Comment.Text(), "shared:")
			for i, id := range v.Names {
				if id.Name == "_" {
					continue
				}

				name := file + ":" + id.Name

				names[name] = strings.TrimSpace(reason) != "" && allowedGlobal(file, group, v, i)

				if i < len(v.Values) {
					if table, ok := lookupData(name, v.Values[i]); ok {
						tables[path.Dir(file)+":"+f.Name.Name+":"+id.Name] = table
					}
				}
			}
		}
	}
}

func lookupData(name string, expr ast.Expr) (lookupTable, bool) {
	table := lookupTable{name: name}

	switch init := expr.(type) {
	case *ast.CompositeLit:
		switch typ := init.Type.(type) {
		case *ast.StructType:
			return table, false
		case *ast.ArrayType:
			table.reference = typ.Len == nil
		case *ast.Ident:
			table.reference = true

			if typ.Obj != nil {
				if spec, ok := typ.Obj.Decl.(*ast.TypeSpec); ok {
					_, value := spec.Type.(*ast.StructType)

					table.reference = !value
				}
			}
		default:
			table.reference = true
		}

		return table, true
	case *ast.CallExpr:
		_, computed := init.Fun.(*ast.FuncLit)

		return table, computed
	}

	return table, false
}

func processResource(file string, doc *ast.CommentGroup, typ ast.Expr) bool {
	if strings.HasSuffix(file, "_test.go") || typ == nil {
		return false
	}

	if doc != nil {
		for _, comment := range doc.List {
			if strings.HasPrefix(comment.Text, "//go:embed ") {
				return true
			}
		}
	}

	switch types.ExprString(typ) {
	case "sync.Map":
		return strings.HasSuffix(file, "_windows.go")
	case "atomic.Uint64", "atomic.Uint32", "atomic.Bool", "int32", "string":
		return strings.HasSuffix(file, "_android_arm64.go")
	}

	switch typ.(type) {
	case *ast.StructType:
		return strings.HasSuffix(file, "_darwin.go")
	case *ast.ArrayType:
		return strings.HasSuffix(file, "_android_arm64.go")
	}

	return false
}

func allowedGlobal(file string, group *ast.GenDecl, v *ast.ValueSpec, i int) bool {
	strict := strings.HasPrefix(file, "anim/") || strings.HasPrefix(file, "widgets/")
	exported := v.Names[i].IsExported()

	if i >= len(v.Values) {
		return !strict && !exported && processResource(file, group.Doc, v.Type)
	}

	if exported {
		call, ok := v.Values[i].(*ast.CallExpr)
		if !ok || !strings.HasPrefix(v.Names[i].Name, "Err") {
			return false
		}

		fn := types.ExprString(call.Fun)

		return fn == "errors.New" || !strict && fn == "fmt.Errorf"
	}

	switch init := v.Values[i].(type) {
	case *ast.CompositeLit:
		if len(init.Elts) == 0 {
			return false
		}

		switch typ := init.Type.(type) {
		case *ast.ArrayType, *ast.MapType:
			return true
		case *ast.StructType:
			fields := typ.Fields.List

			return !strict && len(fields) == 2 && types.ExprString(fields[0].Type) == "sync.Mutex" &&
				types.ExprString(fields[1].Type) == "map[uintptr]int"
		}

		return !strict
	case *ast.CallExpr:
		return !strict && staticInitializer(file, init)
	}

	return false
}

func staticInitializer(file string, call *ast.CallExpr) bool {
	switch fn := call.Fun.(type) {
	case *ast.FuncLit:
		results := fn.Type.Results
		if results == nil || len(results.List) != 1 {
			return false
		}

		array, ok := results.List[0].Type.(*ast.ArrayType)

		return ok && array.Len != nil
	case *ast.SelectorExpr:
		switch types.ExprString(fn) {
		case "errors.New", "fmt.Errorf", "regexp.MustCompile", "time.Now":
			return true
		case "sync.OnceValue", "sync.OnceValues":
			return strings.HasSuffix(file, "_darwin.go") || strings.HasSuffix(file, "_windows.go") ||
				strings.HasSuffix(file, "_x11.go")
		}

		return strings.HasSuffix(file, "_windows.go") &&
			(fn.Sel.Name == "NewProc" || types.ExprString(fn) == "windows.NewLazySystemDLL")
	case *ast.Ident:
		if fn.Name == "wrap2" {
			return true
		}

		return strings.HasSuffix(file, "_darwin_test.go") && fn.Name == "make" &&
			len(call.Args) > 0 && types.ExprString(call.Args[0]) == "chan func()"
	}

	return false
}
