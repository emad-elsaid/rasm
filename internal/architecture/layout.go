// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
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
		if widgetMethod(file, fn) && !strings.HasSuffix(files.PositionFor(fn.Pos(), false).Filename, "_test.go") {
			checkWidgetWrites(files, fn, report)
		}

		if fn.Body != nil && len(fn.Body.List) > 0 && files.Position(fn.Body.Lbrace).Line == lastEnd {
			report("%s: expand the body of %s", files.Position(fn.Pos()), fn.Name)
		}
	}
}

func widgetMethod(file *ast.File, fn *ast.FuncDecl) bool {
	if fn.Recv == nil || fn.Body == nil || len(fn.Recv.List[0].Names) == 0 {
		return false
	}

	name, count := fn.Name.Name, fn.Type.Params.NumFields()
	draw := (name == "Draw" || name == "DrawTree") && count == 1

	if !draw && (name != "Layout" || count != 2) {
		return false
	}

	param, ok := ast.Unparen(fn.Type.Params.List[0].Type).(*ast.StarExpr)
	if !ok {
		return false
	}

	typ := types.ExprString(ast.Unparen(param.X))
	if typ == "Renderer" {
		return importsKernel(file, ".")
	}

	qualifier, qualified := strings.CutSuffix(typ, ".Renderer")

	return qualified && importsKernel(file, qualifier)
}

func checkWidgetWrites(files *token.FileSet, fn *ast.FuncDecl, report func(string, ...any)) {
	receiver := fn.Recv.List[0].Names[0]
	check := func(target ast.Expr) {
		if target != nil && receiverTarget(target, receiver) {
			report("%s: %s must not write %s", files.Position(target.Pos()), fn.Name, types.ExprString(target))
		}
	}

	for node := range ast.Preorder(fn.Body) {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			for _, target := range stmt.Lhs {
				check(target)
			}
		case *ast.IncDecStmt:
			check(stmt.X)
		case *ast.RangeStmt:
			check(stmt.Key)
			check(stmt.Value)
		case *ast.CallExpr:
			id, ok := ast.Unparen(stmt.Fun).(*ast.Ident)
			if !ok || id.Obj != nil || len(stmt.Args) == 0 {
				continue
			}

			switch id.Name {
			case "clear", "copy", "delete":
				check(stmt.Args[0])
			}
		}
	}
}

func receiverTarget(expr ast.Expr, receiver *ast.Ident) bool {
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return x.Obj == receiver.Obj
	case *ast.SelectorExpr:
		return receiverTarget(x.X, receiver)
	case *ast.IndexExpr:
		return receiverTarget(x.X, receiver)
	case *ast.SliceExpr:
		return receiverTarget(x.X, receiver)
	case *ast.TypeAssertExpr:
		return receiverTarget(x.X, receiver)
	case *ast.StarExpr:
		return receiverTarget(x.X, receiver)
	}

	return false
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

// Methods must live in the file that declares their struct (TestMethodFiles).
func methodStructs(file *ast.File) map[*ast.StructType]bool {
	receivers := make(map[string]bool)

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name == "_" {
			continue
		}

		for node := range ast.Preorder(fn.Recv.List[0].Type) {
			if id, ok := node.(*ast.Ident); ok {
				receivers[id.Name] = true

				break
			}
		}
	}

	result := make(map[*ast.StructType]bool)

	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		for _, spec := range group.Specs {
			named, ok := spec.(*ast.TypeSpec)
			if !ok || !receivers[named.Name.Name] {
				continue
			}

			if st, ok := ast.Unparen(named.Type).(*ast.StructType); ok {
				result[st] = true
			}
		}
	}

	return result
}

func embedsBase(file *ast.File, path string, expr ast.Expr) bool {
	if id, ok := expr.(*ast.Ident); ok {
		if id.Name != "Base" || file.Name.Name != "rasm" || filepath.Dir(path) != "." {
			return false
		}

		// The package declaration may be in another file. A local Base resolves to a different object.
		return id.Obj == nil || id.Obj == file.Scope.Lookup("Base")
	}

	sel, ok := expr.(*ast.SelectorExpr)

	return ok && sel.Sel.Name == "Base" && importsKernel(file, types.ExprString(sel.X))
}

func importsKernel(file *ast.File, qualifier string) bool {
	for _, imp := range file.Imports {
		pkg, err := strconv.Unquote(imp.Path.Value)
		if err != nil || pkg != module {
			continue
		}

		name := "rasm"
		if imp.Name != nil {
			name = imp.Name.Name
		}

		if qualifier == name {
			return true
		}
	}

	return false
}

func checkBaseOwnership(files *token.FileSet, file *ast.File, block *ast.StructType, report func(string, ...any)) {
	path := filepath.ToSlash(files.PositionFor(block.Pos(), false).Filename)
	if strings.HasSuffix(path, "_test.go") || strings.HasPrefix(path, "widgets/") ||
		strings.HasPrefix(path, "docs/examples/") || strings.HasPrefix(path, "cmd/") {
		return
	}

	for _, field := range block.Fields.List {
		if len(field.Names) != 0 {
			continue
		}

		expr := field.Type
		if ptr, ok := expr.(*ast.StarExpr); ok {
			expr = ptr.X
		}

		id, plain := expr.(*ast.Ident)
		dot := plain && id.Name == "Base" && id.Obj == nil && importsKernel(file, ".")

		if dot || embedsBase(file, path, expr) {
			pos := files.PositionFor(field.Pos(), false)
			report("%s: embed rasm.Base only in widgets/, docs/examples/ or cmd/", pos)
		}
	}
}

func functionLayout(files *token.FileSet, file *ast.File, report func(string, ...any)) {
	checkDeclarations(files, file, report)

	withMethods := methodStructs(file)

	for node := range ast.Preorder(file) {
		switch block := node.(type) {
		case *ast.TypeSpec:
			if basicType(block.Name.Name) {
				report("%s: do not shadow the built-in type %s", files.Position(block.Pos()), block.Name)
			} else if !independentType(block) {
				report("%s: define %s directly or use the original type", files.Position(block.Pos()), block.Name)
			}
		case *ast.StructType:
			checkBaseOwnership(files, file, block, report)

			if block.Fields.NumFields() != 1 || withMethods[block] {
				continue
			}

			pos := files.PositionFor(block.Pos(), false)
			field := block.Fields.List[0]

			if len(field.Names) != 0 || !embedsBase(file, pos.Filename, field.Type) {
				report("%s: use the field type directly instead of a single-field struct", pos)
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
