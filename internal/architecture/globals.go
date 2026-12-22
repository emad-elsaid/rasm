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
	embedded  bool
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
		escaped := table.reference && aliases[key] || table.embedded && aliases["&"+key]
		if writes[key] || escaped {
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

func recordAddress(writes, aliases map[string]bool, prefix string, f *ast.File, x ast.Expr) {
	name := globalRoot(f, x)
	if name == "" {
		return
	}

	if _, ok := ast.Unparen(x).(*ast.Ident); ok {
		aliases["&"+prefix+name] = true
	} else {
		writes[prefix+name] = true
	}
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
			if n.Op == token.AND {
				recordAddress(writes, aliases, prefix, f, n.X)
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
			v, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			_, reason, _ := strings.Cut(group.Doc.Text()+v.Doc.Text()+v.Comment.Text(), "shared:")
			for i, id := range v.Names {
				if id.Name == "_" {
					continue
				}

				name := file + ":" + id.Name

				names[name] = strings.TrimSpace(reason) != "" && allowedGlobal(file, group, v, i)

				if table, ok := lookupData(name, group.Doc, v, i); ok {
					tables[path.Dir(file)+":"+f.Name.Name+":"+id.Name] = table
				}
			}
		}
	}
}

func lookupData(name string, doc *ast.CommentGroup, v *ast.ValueSpec, i int) (lookupTable, bool) {
	table := lookupTable{name: name}
	if i >= len(v.Values) {
		table.reference = v.Type != nil && types.ExprString(v.Type) == "[]byte"
		table.embedded = embedded(doc)

		return table, table.embedded
	}

	switch init := v.Values[i].(type) {
	case *ast.CompositeLit:
		switch typ := init.Type.(type) {
		case *ast.StructType:
			return table, false
		case *ast.ArrayType:
			table.reference = typ.Len == nil
		case *ast.MapType:
			table.reference = true
		}

		return table, true
	case *ast.CallExpr:
		return table, true
	}

	return table, false
}

func embedded(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}

	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:embed ") {
			return true
		}
	}

	return false
}

func processResource(file, name string, doc *ast.CommentGroup, typ ast.Expr) bool {
	if strings.HasSuffix(file, "_test.go") || typ == nil {
		return false
	}

	if embedded(doc) {
		return true
	}

	switch file {
	case "host/win32/window_windows.go":
		return name == "threads" && types.ExprString(typ) == "sync.Map"
	case "host/cocoa/app_darwin.go":
		_, ok := typ.(*ast.StructType)

		return name == "app" && ok
	case "host/android/native_android_arm64.go", "host/android/clipboard_android_arm64.go":
		switch types.ExprString(typ) {
		case "atomic.Uint64", "atomic.Uint32", "atomic.Bool", "int32", "string":
			return true
		}

		_, ok := typ.(*ast.ArrayType)

		return ok
	}

	return false
}

func allowedGlobal(file string, group *ast.GenDecl, v *ast.ValueSpec, i int) bool {
	if v.Names[i].IsExported() {
		return false
	}

	strict := strings.HasPrefix(file, "anim/") || strings.HasPrefix(file, "widgets/")
	if i >= len(v.Values) {
		return !strict && processResource(file, v.Names[i].Name, group.Doc, v.Type)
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

			return file == "gpu/internal/egl/display.go" && v.Names[i].Name == "displays" &&
				len(fields) == 2 && types.ExprString(fields[0].Type) == "sync.Mutex" &&
				types.ExprString(fields[1].Type) == "map[uintptr]int"
		}

		switch types.ExprString(init.Type) {
		case "artwork":
			return path.Dir(file) == "icons"
		case "builtinOp":
			return file == "core/expr.go"
		case "rasm.Color":
			return file == "docs/examples/todo/main.go"
		}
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
		case "regexp.MustCompile":
			return true
		case "time.Now":
			return file == "input.go"
		case "sync.OnceValue":
			return file == "shell/desktop_darwin.go"
		case "sync.OnceValues":
			return file == "host/win32/window_windows.go" || file == "shell/desktop_windows.go"
		}

		return (strings.HasPrefix(file, "host/win32/") || file == "shell/desktop_windows.go") &&
			strings.HasSuffix(file, "_windows.go") &&
			(fn.Sel.Name == "NewProc" || types.ExprString(fn) == "windows.NewLazySystemDLL")
	case *ast.Ident:
		if fn.Name == "wrap2" {
			return file == "core/expr.go"
		}

		return file == "host/cocoa/window_darwin_test.go" && fn.Name == "make" &&
			len(call.Args) > 0 && types.ExprString(call.Args[0]) == "chan func()"
	}

	return false
}
