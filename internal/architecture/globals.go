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
					names[file+":"+id.Name] = strings.TrimSpace(reason) != "" && allowedGlobal(file, group, v, i)
				}
			}
		}
	}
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
	case "atomic.Uint64", "sync.Mutex", "sync.Map":
		return true
	case "*Window":
		return strings.HasSuffix(file, "_wasm.go")
	case "atomic.Uint32", "atomic.Bool", "int32", "string":
		return strings.HasSuffix(file, "_android_arm64.go")
	}

	switch typ.(type) {
	case *ast.StructType:
		return strings.HasSuffix(file, "_darwin.go") || strings.HasSuffix(file, "_x11.go")
	case *ast.ArrayType:
		return strings.HasSuffix(file, "_android_arm64.go")
	}

	return false
}

func allowedGlobal(file string, group *ast.GenDecl, v *ast.ValueSpec, i int) bool {
	strict := strings.HasPrefix(file, "anim/") || strings.HasPrefix(file, "widgets/")

	if i >= len(v.Values) {
		return !strict && processResource(file, group.Doc, v.Type)
	}

	switch init := v.Values[i].(type) {
	case *ast.UnaryExpr:
		lit, ok := init.X.(*ast.CompositeLit)

		return !strict && ok && init.Op == token.AND && len(lit.Elts) > 0 && types.ExprString(lit.Type) == "Icon"
	case *ast.CompositeLit:
		if len(init.Elts) == 0 {
			return !strict && nativeHandleMap(init)
		}

		switch init.Type.(type) {
		case *ast.ArrayType, *ast.MapType:
			return true
		}

		return !strict
	case *ast.CallExpr:
		if strict {
			return ast.IsExported(v.Names[i].Name) && types.ExprString(init.Fun) == "errors.New"
		}

		return staticInitializer(init)
	}

	return false
}

func nativeHandleMap(lit *ast.CompositeLit) bool {
	m, ok := lit.Type.(*ast.MapType)

	return ok && types.ExprString(m.Key) == "uintptr"
}

func staticInitializer(call *ast.CallExpr) bool {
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
		case "errors.New", "fmt.Errorf", "regexp.MustCompile", "sync.OnceValue", "sync.OnceValues",
			"time.Now", "windows.NewLazySystemDLL":
			return true
		}

		return fn.Sel.Name == "NewProc"
	case *ast.Ident:
		if fn.Name == "wrap2" {
			return true
		}

		return fn.Name == "make" && len(call.Args) > 0 &&
			(types.ExprString(call.Args[0]) == "map[objc.ID]*statusItem" || types.ExprString(call.Args[0]) == "chan func()")
	}

	return false
}
