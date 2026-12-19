// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

const module = "github.com/emad-elsaid/bui-go"

func TestMatchingSourceFiles(t *testing.T) {
	walkGoFiles(t, func(path string) {
		stem, ok := strings.CutSuffix(path, "_test.go")
		if !ok {
			return
		}

		source := strings.TrimSuffix(stem, "_bench") + ".go"
		info, err := os.Stat(source)
		if err != nil || !info.Mode().IsRegular() || strings.HasSuffix(source, "_test.go") {
			t.Errorf("%s: expected matching source file %s", path, source)
		}
	})
}

func TestMatchingTestFunctions(t *testing.T) {
	files := token.NewFileSet()
	names := map[string]map[string]bool{}
	seen := map[string]token.Position{}
	var tests []*ast.FuncDecl

	walkGoFiles(t, func(path string) {
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		dir := filepath.Dir(path)
		testFile := strings.HasSuffix(path, "_test.go")
		if testFile {
			checkSubtests(t, files, file)
		}
		if names[dir] == nil {
			names[dir] = map[string]bool{}
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if !testFile {
				names[dir][testName(fn)] = true
			} else if checkTestPlacement(t, path, fn) {
				tests = append(tests, fn)
			}
		}
	})

	for _, fn := range tests {
		pos := files.PositionFor(fn.Name.Pos(), false)
		name := fn.Name.Name
		key := filepath.Join(filepath.Dir(pos.Filename), name)
		if prev, ok := seen[key]; ok {
			t.Errorf("%s: duplicate %s; add a t.Run case to %s", pos, name, prev)
		}
		seen[key] = pos

		if pos.Filename == "doc_test.go" && repositoryCheck(name) {
			continue
		}
		if !names[filepath.Dir(pos.Filename)][name] {
			t.Errorf(
				"%s: %s must match TestFunction or TestType_Method in this package; use t.Run for cases",
				pos,
				name,
			)
		}
	}
}

func checkSubtests(t *testing.T, files *token.FileSet, file *ast.File) {
	for _, imp := range file.Imports {
		if strings.Trim(imp.Path.Value, "\"`") != "testing" {
			continue
		}
		prefix := "testing."
		if imp.Name != nil {
			prefix = strings.TrimLeft(imp.Name.Name+".", ".")
		}

		for _, decl := range file.Decls {
			checkTestRuns(t, files, decl, "*"+prefix+"T")
		}
	}
}

func testHandles(decl ast.Decl, testType string) map[string]bool {
	handles := map[string]bool{}

	for node := range ast.Preorder(decl) {
		field, ok := node.(*ast.Field)
		if !ok || types.ExprString(field.Type) != testType {
			continue
		}

		for _, id := range field.Names {
			handles[id.Name] = true
		}
	}

	return handles
}

func checkTestRuns(t *testing.T, files *token.FileSet, decl ast.Decl, testType string) {
	fn, ok := decl.(*ast.FuncDecl)
	test := ok && isTest(fn)
	handles := testHandles(decl, testType)
	inline := map[ast.Expr]bool{}
	isRun := func(expr ast.Expr) bool {
		sel, ok := expr.(*ast.SelectorExpr)

		return ok && sel.Sel.Name == "Run" && handles[types.ExprString(sel.X)]
	}

	for node := range ast.Preorder(decl) {
		switch n := node.(type) {
		case *ast.FuncDecl:
			if !test && testSignature(n.Type, testType) {
				t.Errorf("%s: %s has a test signature; inline it in its Test function", files.Position(n.Pos()), n.Name)
			}
		case *ast.FuncLit:
			if !inline[n] && testSignature(n.Type, testType) {
				t.Errorf("%s: put the test body directly in t.Run", files.Position(n.Pos()))
			}
		case *ast.CallExpr:
			if !test || len(n.Args) != 2 || !isRun(n.Fun) {
				continue
			}
			if body, ok := n.Args[1].(*ast.FuncLit); ok {
				inline[n.Fun], inline[body] = true, true
			}
		case *ast.SelectorExpr:
			if isRun(n) && !inline[n] {
				t.Errorf(
					"%s: use t.Run(name, func(t *testing.T) { ... }) inside a Test function",
					files.Position(n.Pos()),
				)
			}
		}
	}
}

func testSignature(fn *ast.FuncType, testType string) bool {
	return fn.Results == nil && fn.Params.NumFields() == 1 && types.ExprString(fn.Params.List[0].Type) == testType
}

func repositoryCheck(name string) bool {
	switch name {
	case "TestWidgetStructure",
		"TestFunctionLayout", "TestMatchingSourceFiles", "TestMatchingTestFunctions":
		return true
	}

	return false
}

func checkTestPlacement(t *testing.T, path string, fn *ast.FuncDecl) bool {
	t.Helper()
	benchFile := strings.HasSuffix(path, "_bench_test.go")
	if fn.Recv == nil && hasEntryPrefix(fn.Name.Name, "Benchmark") && !benchFile {
		t.Errorf("%s: %s belongs in a _bench_test.go file", path, fn.Name)
	}
	test := isTest(fn)
	if test && benchFile {
		t.Errorf("%s: %s belongs in a regular test file", path, fn.Name)
	}

	return test
}

func hasEntryPrefix(name, prefix string) bool {
	suffix, ok := strings.CutPrefix(name, prefix)
	first, _ := utf8.DecodeRuneInString(suffix)

	return ok && !unicode.IsLower(first)
}

func isTest(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !hasEntryPrefix(fn.Name.Name, "Test") {
		return false
	}
	if fn.Name.Name == "TestMain" && fn.Type.Params.NumFields() == 1 {
		if ptr, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr); ok {
			typ := types.ExprString(ptr.X)

			return typ != "M" && !strings.HasSuffix(typ, ".M")
		}
	}

	return true
}

func testName(fn *ast.FuncDecl) string {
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

func walkGoFiles(t *testing.T, visit func(string)) {
	t.Helper()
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
		if strings.HasSuffix(name, ".go") {
			visit(path)
		}

		return nil
	})
	require.NoError(t, err)
}

func TestFunctionLayout(t *testing.T) {
	walkGoFiles(t, func(path string) {
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		require.NoError(t, err)
		if ast.IsGenerated(file) {
			return
		}

		checkDeclarations(t, files, file)
		checkBlocks(t, files, file, !strings.HasSuffix(path, "_test.go"))
	})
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

func TestWidgetStructure(t *testing.T) {
	t.Run("NoNewCustomAdapters", func(t *testing.T) {
		require.NoDirExists(t, "kit/widgets/custom", "implement each widget directly on kit.Base")
		walkGoFiles(t, func(path string) {
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
			require.NoError(t, err)
			checkWidgetInterfaces(t, files, file, filepath.ToSlash(path))

			for _, imp := range file.Imports {
				pkg, err := strconv.Unquote(imp.Path.Value)
				require.NoError(t, err)
				require.NotEqual(t, module+"/kit/widgets/custom", pkg, "%s: embed kit.Base", path)
			}
		})
	})

	t.Run("WidgetMethodBoundaries", func(t *testing.T) {
		for _, tc := range []struct {
			widget kit.Widget
			absent []string
		}{
			{(*label.Label)(nil), []string{"SetRows", "SetValue", "SetIconOn", "SetEmboss", "SetLive"}},
			{(*button.Button)(nil), []string{"SetRows", "SetTextValue", "SetIconOn", "SetBold", "SetValue"}},
			{(*checkbox.Checkbox)(nil), []string{"SetIcon", "SetMin", "SetText"}},
			{(*textarea.Textarea)(nil), []string{"SetMask", "SetPlaceholder", "SetLive", "SetIcon"}},
			{(*hotkey.Hotkey)(nil), []string{"SetMask", "SetPlaceholder", "SetLive"}},
			{(*list.List)(nil), []string{"SetPrecision", "SetStep", "SetMin", "SetScrollX"}},
			{(*dropdown.Dropdown)(nil), []string{"SetInteger", "SetSuffix", "SetMax"}},
			{(*panel.Panel)(nil), []string{"SetValue", "SetDefault", "SetRows"}},
			{(*meter.Meter)(nil), []string{"SetPrecision", "SetSuffix", "SetInteger"}},
			{(*frame.Frame)(nil), []string{"SetSpacing", "SetAlign", "SetIcon"}},
		} {
			typ := reflect.TypeOf(tc.widget)
			t.Run(typ.Elem().Name(), func(t *testing.T) {
				for _, name := range tc.absent {
					_, found := typ.MethodByName(name)
					require.False(t, found, "%v promotes %s", typ, name)
				}
			})
		}
	})

	const root = "kit/widgets"
	demos, err := filepath.Glob("docs/examples/*/*/widget.go")
	require.NoError(t, err)
	load := widgetImporter(t, demos)
	kernel := load(t, "kit").Scope()
	widget := kernel.Lookup("Widget").Type().Underlying().(*types.Interface)
	checkWidgetTypes(t, kernel, widget, "Base")

	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	var dirs []string

	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "internal" {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	require.NotEmpty(t, dirs)

	for _, demo := range demos {
		dirs = append(dirs, filepath.Dir(demo))
	}

	for _, dir := range dirs {
		name := filepath.Base(dir)
		t.Run(name, func(t *testing.T) {
			pkg := load(t, dir)
			require.Equal(t, name, pkg.Name())
			scope := pkg.Scope()
			constructor, ok := scope.Lookup("New").(*types.Func)
			require.True(t, ok, "missing constructor New")
			sig := constructor.Signature()
			require.Equal(t, 1, sig.Results().Len())
			ptr, ok := sig.Results().At(0).Type().(*types.Pointer)
			require.True(t, ok, "New must return a concrete pointer")
			require.True(t, types.Implements(ptr, widget), "%s is not a widget", ptr)
			typ, ok := ptr.Elem().(*types.Named)
			require.True(t, ok && typ.Obj().Pkg() == pkg, "return the package's own widget")
			require.Equal(t, name, strings.ToLower(typ.Obj().Name()))
			checkWidgetOwnership(t, kernel, ptr)
			checkWidgetFiles(t, dir, typ.Obj().Name(), scope.Lookup("Opt") != nil)
			checkWidgetTypes(t, scope, widget, typ.Obj().Name())
			checkWidgetParameters(t, scope, sig, widget)
		})
	}
}

func checkWidgetInterfaces(t *testing.T, files *token.FileSet, file *ast.File, path string) {
	if !strings.HasPrefix(path, "kit/") && !strings.HasPrefix(path, "cmd/") &&
		!strings.HasPrefix(path, "docs/examples/") {
		return
	}

	for node := range ast.Preorder(file) {
		iface, ok := node.(*ast.InterfaceType)
		if !ok {
			continue
		}

		for _, field := range iface.Methods.List {
			if len(field.Names) == 0 {
				continue
			}
			params := field.Type.(*ast.FuncType).Params
			if field.Names[0].Name == "Draw" && !rendererOnly(params) {
				t.Errorf(
					"%s: implement Draw(*kit.Renderer) on the widget instead of a drawing adapter",
					files.Position(field.Pos()),
				)
			}

			for _, param := range params.List {
				typ := types.ExprString(param.Type)
				if strings.HasPrefix(path, "kit/widgets/") && strings.EqualFold(typ, "*"+file.Name.Name) {
					t.Errorf(
						"%s: implement %s on %s instead of a delegate",
						files.Position(field.Pos()),
						field.Names[0],
						typ,
					)
				}
			}
		}
	}
}

func rendererOnly(params *ast.FieldList) bool {
	if params.NumFields() != 1 {
		return false
	}
	ptr, ok := params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	if sel, ok := ptr.X.(*ast.SelectorExpr); ok {
		return sel.Sel.Name == "Renderer"
	}
	id, ok := ptr.X.(*ast.Ident)

	return ok && id.Name == "Renderer"
}

func checkWidgetOwnership(t *testing.T, kernel *types.Scope, ptr *types.Pointer) {
	t.Helper()
	base := types.NewPointer(kernel.Lookup("Base").Type())
	want, _, _ := types.LookupFieldOrMethod(base, false, nil, "BaseWidget")
	got, _, _ := types.LookupFieldOrMethod(ptr, false, nil, "BaseWidget")
	require.Same(t, want, got, "%s must promote BaseWidget from kit.Base", ptr)
}

func widgetImporter(t *testing.T, demos []string) func(*testing.T, string) *types.Package {
	cmd := exec.Command("go", "list", "-deps", "-export", "-f", "{{.ImportPath}} {{.Export}}",
		"./kit/widgets/...")

	for _, demo := range demos {
		cmd.Args = append(cmd.Args, "./"+filepath.ToSlash(filepath.Dir(demo)))
	}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	archives := map[string]string{}

	for line := range strings.Lines(string(out)) {
		path, archive, _ := strings.Cut(strings.TrimSpace(line), " ")
		archives[path] = archive
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(archives[path])
	})

	return func(t *testing.T, dir string) *types.Package {
		t.Helper()
		pkg, err := imp.Import(module + "/" + filepath.ToSlash(dir))
		require.NoError(t, err, "loading %s", dir)

		return pkg
	}
}

func checkWidgetTypes(t *testing.T, scope *types.Scope, widget *types.Interface, want string) {
	var found []string

	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if fn, ok := obj.(*types.Func); ok && want != "Base" && fn.Exported() {
			checkConstructor(t, fn, scope.Lookup(want).Type())
		}
		typ, ok := obj.(*types.TypeName)
		if !ok {
			continue
		}
		if _, ok := typ.Type().Underlying().(*types.Struct); ok &&
			types.Implements(types.NewPointer(typ.Type()), widget) {
			found = append(found, name)
		}
	}
	require.Equal(t, []string{want}, found)
}

func checkConstructor(t *testing.T, fn *types.Func, widget types.Type) {
	name := fn.Name()
	if name == "New" {
		return
	}
	require.False(t, strings.HasPrefix(name, "New"), "%s: use options for variants", name)

	switch fn.Pkg().Name() + "." + name {
	case "screen.AreaScreen", "menu.OpenMenu", "menu.MenuShow", "pie.OpenPie", "pie.PieMenuShow":
		return // Owner lookup and popup operations.
	}

	for result := range fn.Signature().Results().Variables() {
		require.False(t, types.Identical(result.Type(), types.NewPointer(widget)), "%s: use New", name)
	}
}

func checkWidgetParameters(t *testing.T, scope *types.Scope, sig *types.Signature, widget *types.Interface) {
	params := sig.Params()
	end := params.Len()
	if sig.Variadic() {
		end--
		child := params.At(end).Type().(*types.Slice).Elem()
		require.True(t, types.Implements(child, widget), "expected variadic children, got %s", child)
	}
	opt := scope.Lookup("Opt")
	if opt == nil {
		return
	}
	fields, ok := opt.Type().Underlying().(*types.Struct)
	require.True(t, ok, "Opt must be a struct")
	require.Positive(t, fields.NumFields(), "omit empty Opt")
	require.Positive(t, end, "missing Opt parameter")
	require.True(t, types.Identical(params.At(end-1).Type(), opt.Type()), "pass Opt by value before children")

	for i := range end - 1 {
		param := params.At(i).Type()
		if ptr, ok := param.(*types.Pointer); ok {
			param = ptr.Elem()
		}
		require.False(t, types.Identical(param, opt.Type()), "duplicate Opt")
	}
}

func checkWidgetFiles(t *testing.T, dir, name string, options bool) {
	files := token.NewFileSet()
	read := func(name string) *ast.File {
		f, err := parser.ParseFile(files, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		return f
	}
	w := read("widget.go")
	require.True(t, definesType(w, name), "define %s in widget.go", name)
	if options {
		require.True(t, definesType(read("opt.go"), "Opt"), "define Opt in opt.go")
	} else {
		require.NoFileExists(t, filepath.Join(dir, "opt.go"))
	}

	for _, decl := range w.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "New" {
			checkWidgetTests(t, read("widget_test.go"))

			return
		}
	}
	t.Fatal("define New in widget.go")
}

func definesType(file *ast.File, name string) bool {
	for node := range ast.Preorder(file) {
		if typ, ok := node.(*ast.TypeSpec); ok && typ.Name.Name == name {
			return true
		}
	}

	return false
}

func checkWidgetTests(t *testing.T, file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
			continue
		}
		if fn.Type.Params.NumFields() == 1 && fn.Body != nil && len(fn.Body.List) > 0 {
			return
		}
	}
	t.Fatal("missing widget tests")
}
