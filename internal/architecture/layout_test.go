// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestMatchingSourceFiles(t *testing.T) {
	t.Chdir("../..")
	walkGoFiles(t, func(path string) {
		source, ok := matchingSourceFiles(path)
		if !ok {
			return
		}

		info, err := os.Stat(source)
		if err != nil || !info.Mode().IsRegular() || strings.HasSuffix(source, "_test.go") {
			t.Errorf("%s: expected matching source file %s", path, source)
		}
	})
}

func TestMatchingStructFiles(t *testing.T) {
	t.Chdir("../..")

	targets, err := exec.CommandContext(t.Context(), "go", "tool", "dist", "list").Output()
	require.NoError(t, err)

	systems := map[string]bool{}
	arches := map[string]bool{}

	for target := range strings.FieldsSeq(string(targets)) {
		system, arch, _ := strings.Cut(target, "/")

		systems[system] = true
		arches[arch] = true
	}

	files := token.NewFileSet()

	walkGoFiles(t, func(path string) {
		if strings.HasPrefix(filepath.ToSlash(path), "widgets/") {
			return
		}

		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		stem := matchingStructFiles(path, systems, arches)

		ast.Inspect(file, func(node ast.Node) bool {
			switch d := node.(type) {
			case *ast.File, *ast.GenDecl:
				return true
			case *ast.TypeSpec:
				if _, ok := ast.Unparen(d.Type).(*ast.StructType); !ok || d.Assign.IsValid() || !d.Name.IsExported() {
					return false
				}

				if path == "events.go" && (d.Name.Name == "EventKind" || strings.HasSuffix(d.Name.Name, "Event")) {
					return false
				}

				if !strings.EqualFold(stem, strings.ReplaceAll(d.Name.Name, "_", "")) {
					pos := files.PositionFor(d.Pos(), false)

					t.Errorf("%s: exported struct %s must match its filename", pos, d.Name)
				}
			}

			return false
		})
	})
}

func TestMatchingTestFunctions(t *testing.T) {
	files := token.NewFileSet()
	names := map[string]map[string]bool{}
	seen := map[string]token.Position{}

	var tests []*ast.FuncDecl

	t.Chdir("../..")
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
				names[dir][matchingTestFunctions(fn)] = true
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

		if !names[filepath.Dir(pos.Filename)][name] {
			t.Errorf(
				"%s: %s must match TestFunction or TestType_Method in this package; use t.Run for cases",
				pos,
				name,
			)
		}
	}
}

func TestIndependentType(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         bool
	}{
		{"alias", "type X = int", false},
		{"local", "type X Y", false},
		{"qualified", "type X (pkg.Y)", false},
		{"generic", "type X Y[int]", false},
		{"multiple arguments", "type X pkg.Y[int, string]", false},
		{"generic alias", "type X[T any] = []T", false},
		{"local group", "func f() {\n type (X = struct{})\n}", false},
		{"local group definition", "func f() {\n type (X struct{})\n}", true},
		{"shadowed primitive", "type int struct{}\ntype X int", false},
		{"enum", "type X byte", true},
		{"foreign base", "type X struct { pkg.Base }", false},
		{"kernel base", "type X struct { Base }", true},
		{"shadowed base", "func f() {\n type Base struct { a, b int }\n type X struct { Base }\n}", false},
		{"base before shadow", "func f() {\n type X struct { Base }\n type Base struct { a, b int }\n}", true},
		{"widget", `import ui "github.com/emad-elsaid/rasm"; type X struct { ui.Base }`, true},
		{"named base", `import "github.com/emad-elsaid/rasm"; type X struct { b rasm.Base }`, false},
		{"value method", "type X struct { n int }\nfunc (X) Value() {}", true},
		{"generic pointer method", "type X[T any] struct { n T }\nfunc (*X[T]) Reset() {}", true},
		{"method on another type", "type X struct { n int }\nfunc (*Y) Reset() {}", false},
		{"local shadow", "type X struct{}\nfunc (*X) Reset() {}\nfunc f() {\n type X struct { n int }\n}", false},
		{"anonymous", "var x struct { n int }", false},
		{"one field", "type X struct { n int }", false},
		{"grouped fields", "type X struct { a,b int }", true},
		{"empty", "type X struct{}", true},
		{"array", "type X [2]float32", true},
		{"function", "type X func(pkg.Y)", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := token.NewFileSet()
			path := "fixture_test.go"
			file, err := parser.ParseFile(files, path, "package rasm\n"+tc.source, parser.ParseComments)
			require.NoError(t, err)

			var reports int

			functionLayout(files, file, func(string, ...any) { reports++ })
			require.Equal(t, tc.want, reports == 0)
		})
	}
}

func TestFunctionLayout(t *testing.T) {
	t.Chdir("../..")

	t.Run("WidgetWrites", func(t *testing.T) {
		const src = `package widget

import ui "github.com/emad-elsaid/rasm"

func (w *Control) Layout(rd *ui.Renderer, c ui.Constraints) (int, int) {
	w.Label.Align, c.Width = 1, 2
	return w.Width, c.Height
}

func (w *Control) Draw(rd *ui.Renderer) {
	w.items[0].x++
	w.data.([]int)[0]++
	copy(w.items[:], items)
	clear(w.cache)
	delete(w.ids, id)
	if w := local(); w != nil {
		w.x = 2
	}
}

func (w *Control) DrawTree(rd *ui.Renderer) {
	for _, w.index = range items {
		(*w).x += 2
	}
}

func (w *Control) Init() {
	w.x = 3
}`

		want := []any{
			"w.Label.Align", "w.items[0].x", "w.data.([]int)[0]", "w.items[:]", "w.cache", "w.ids", "w.index", "(*w).x",
		}
		for _, tc := range []struct {
			path, source string
			want         []any
		}{
			{"alias.go", src, want},
			{"dot.go", strings.NewReplacer("import ui ", "import . ", "ui.", "").Replace(src), want},
			{"foreign.go", strings.Replace(src, module, "other", 1), nil},
			{"widget_test.go", src, nil},
		} {
			t.Run(tc.path, func(t *testing.T) {
				files := token.NewFileSet()
				file, err := parser.ParseFile(files, tc.path, tc.source, 0)
				require.NoError(t, err)

				var writes []any

				functionLayout(files, file, func(msg string, args ...any) {
					require.Contains(t, msg, "must not write")

					writes = append(writes, args[2])
				})
				require.Equal(t, tc.want, writes)
			})
		}
	})

	t.Run("BaseOwnership", func(t *testing.T) {
		const (
			imported = `package other; import ui "github.com/emad-elsaid/rasm"; `
			widget   = imported + `type X struct { ui.Base; n int }`
		)

		for _, tc := range []struct {
			path, source string
			reject       bool
		}{
			{"root.go", `package rasm; type X struct { Base }`, true},
			{"overlay.go", "package rasm\n\nfunc f() {\n _ = struct { *Base; n int }{}\n}", true},
			{"other/widget.go", widget, true},
			{"other/pointer.go", imported + `type X struct { *ui.Base; n int }`, true},
			{"other/dot.go", `package other; import . "github.com/emad-elsaid/rasm"; type X struct { Base; n int }`, true},
			{"other/local.go", `package other
import . "github.com/emad-elsaid/rasm"

func f() {
	type Base struct{}
	type X struct { Base; n int }
}`, false},
			{"other/named.go", imported + `type X struct { owner ui.Base; n int }`, false},
			{"other/foreign.go", `package other; type X struct { Base; n int }`, false},
			{"widgets/x/widget.go", widget, false},
			{"docs/examples/x/main.go", widget, false},
			{"cmd/showcase/x.go", widget, false},
			{"root_test.go", `package rasm; type X struct { Base }`, false},
		} {
			t.Run(tc.path, func(t *testing.T) {
				files := token.NewFileSet()
				file, err := parser.ParseFile(files, tc.path, tc.source, parser.ParseComments)
				require.NoError(t, err)

				var reports []string

				functionLayout(files, file, func(msg string, _ ...any) {
					reports = append(reports, msg)
				})

				if tc.reject {
					require.Len(t, reports, 1)
					require.Contains(t, reports[0], "embed rasm.Base only")
				} else {
					require.Empty(t, reports)
				}
			})
		}
	})

	names := make(map[string]string)

	t.Run("NoNewCustomAdapters", func(t *testing.T) {
		require.NoDirExists(t, "widgets/custom", "implement each widget directly on rasm.Base")
		walkGoFiles(t, func(path string) {
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
			require.NoError(t, err)
			checkWidgetInterfaces(t, files, file, filepath.ToSlash(path))
			checkImportNames(t, files, file, names)

			if strings.HasPrefix(filepath.ToSlash(path), "widgets/") && !strings.HasSuffix(path, "_test.go") {
				checkTextOwnership(t, files, file)
			}

			for _, imp := range file.Imports {
				pkg, err := strconv.Unquote(imp.Path.Value)
				require.NoError(t, err)
				require.NotEqual(t, module+"/widgets/custom", pkg, "%s: embed rasm.Base", path)
			}
		})
	})

	walkGoFiles(t, func(path string) {
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.ParseComments)
		require.NoError(t, err)

		functionLayout(files, file, t.Errorf)
		checkRectangles(t, files, file)
	})
}

func checkSubtests(t *testing.T, files *token.FileSet, file *ast.File) {
	t.Helper()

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
	t.Helper()

	fn, ok := decl.(*ast.FuncDecl)
	test := ok && isTest(fn)

	if ok && !test && testSignature(fn.Type, testType) {
		t.Errorf("%s: %s has a test signature; inline it in its Test function", files.Position(fn.Pos()), fn.Name)
	}

	handles := testHandles(decl, testType)
	inline := map[ast.Expr]bool{}
	isRun := func(expr ast.Expr) bool {
		sel, ok := expr.(*ast.SelectorExpr)

		return ok && sel.Sel.Name == "Run" && handles[types.ExprString(sel.X)]
	}

	for node := range ast.Preorder(decl) {
		switch n := node.(type) {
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

	if test && len(inline) == 0 {
		checkTestLength(t, files, fn)
	}
}

func checkTestLength(t *testing.T, files *token.FileSet, fn *ast.FuncDecl) {
	t.Helper()

	if files.Position(fn.End()).Line-files.Position(fn.Pos()).Line-1 > 60 {
		t.Errorf("%s: split long tests into inline subtests", files.Position(fn.Pos()))
	}
}

func testSignature(fn *ast.FuncType, testType string) bool {
	return fn.Results == nil && fn.Params.NumFields() == 1 && types.ExprString(fn.Params.List[0].Type) == testType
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

func packageNames(t *testing.T, names map[string]string, imports []*ast.ImportSpec) {
	t.Helper()

	var paths []string

	for _, imp := range imports {
		path, err := strconv.Unquote(imp.Path.Value)
		require.NoError(t, err)

		if names[path] == "" {
			paths = append(paths, path)
		}
	}

	if len(paths) == 0 {
		return
	}

	cmd := exec.CommandContext(t.Context(), "go", "list", "-e", "-f", "{{.ImportPath}}\t{{.Name}}", "--")

	cmd.Args = append(cmd.Args, paths...)

	out, err := cmd.Output()
	require.NoError(t, err)

	for line := range strings.SplitSeq(string(out), "\n") {
		if path, name, ok := strings.Cut(line, "\t"); ok {
			names[path] = name
		}
	}
}

func checkImportNames(t *testing.T, files *token.FileSet, file *ast.File, names map[string]string) {
	t.Helper()

	if !slices.ContainsFunc(file.Imports, func(imp *ast.ImportSpec) bool {
		return imp.Name != nil && imp.Name.Name != "_"
	}) {
		return
	}

	packageNames(t, names, file.Imports)

	used := make(map[string]bool)

	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		require.NoError(t, err)

		if imp.Name == nil || imp.Name.Name == names[path] {
			used[names[path]] = true
		}
	}

	for _, imp := range file.Imports {
		if imp.Name == nil || imp.Name.Name == "_" {
			continue
		}

		path, err := strconv.Unquote(imp.Path.Value)
		require.NoError(t, err)

		name := names[path]
		if name == "" || imp.Name.Name == "." || imp.Name.Name != name && !used[name] {
			t.Errorf(
				"%s: keep the declared name of %s; rename shadowing locals instead",
				files.Position(imp.Pos()),
				path,
			)
		}
	}
}

func imagePrefix(file *ast.File) string {
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != "image" || imp.Name == nil {
			continue
		}

		if imp.Name.Name == "." {
			return ""
		}

		return imp.Name.Name + "."
	}

	return "image."
}

func checkRectangles(t *testing.T, files *token.FileSet, file *ast.File) {
	t.Helper()

	prefix := imagePrefix(file)

	for node := range ast.Preorder(file) {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			continue
		}

		pos := files.Position(spec.Pos())
		body, isStruct := ast.Unparen(spec.Type).(*ast.StructType)
		layout := file.Name.Name == "rasm" && spec.Name.Name == "Rect"

		if layout && (!isStruct || spec.TypeParams != nil || spec.Assign.IsValid()) {
			t.Errorf("%s: rasm.Rect must be a concrete float32 struct", pos)
		}

		if spec.Name.Name == "PixelRect" || types.ExprString(ast.Unparen(spec.Type)) == prefix+"Rectangle" {
			t.Errorf("%s: use image.Rectangle directly for pixel bounds", pos)
		}

		if !isStruct {
			continue
		}

		edges := rectangleFields(body)

		if layout {
			want := map[string]string{"xmin": "float32", "ymin": "float32", "xmax": "float32", "ymax": "float32"}
			if !maps.Equal(edges, want) {
				t.Errorf("%s: rasm.Rect must have four float32 edges", pos)
			}

			continue
		}

		coordinates := edges["xmin"] != "" && edges["ymin"] != "" && edges["xmax"] != "" && edges["ymax"] != ""
		points := edges["min"] == prefix+"Point" && edges["max"] == prefix+"Point"

		if coordinates || points {
			t.Errorf("%s: use rasm.Rect for layout or image.Rectangle for pixels", pos)
		}
	}
}

func rectangleFields(body *ast.StructType) map[string]string {
	fields := map[string]string{}

	for _, field := range body.Fields.List {
		if len(field.Names) == 0 {
			fields[""] = types.ExprString(field.Type)
		}

		for _, name := range field.Names {
			fields[strings.ToLower(name.Name)] = types.ExprString(field.Type)
		}
	}

	return fields
}

func checkTextOwnership(t *testing.T, files *token.FileSet, file *ast.File) {
	t.Helper()

	switch file.Name.Name {
	case "text", "textfield", "textarea", "richtext":
		return
	}

	for node := range ast.Preorder(file) {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		switch sel.Sel.Name {
		case "TextWidth", "MeasureText", "DrawText", "DrawTextAt", "DrawPadded", "DrawTextRun":
		default:
			continue
		}

		t.Errorf("%s: compose a text widget instead of calling %s", files.Position(sel.Pos()), sel.Sel.Name)
	}
}

func checkWidgetInterfaces(t *testing.T, files *token.FileSet, file *ast.File, path string) {
	t.Helper()

	for node := range ast.Preorder(file) {
		iface, ok := node.(*ast.InterfaceType)
		if !ok {
			continue
		}

		for _, field := range iface.Methods.List {
			if len(field.Names) == 0 {
				continue
			}

			method, ok := field.Type.(*ast.FuncType)
			require.True(t, ok)

			params := method.Params
			if field.Names[0].Name == "Draw" && !rendererOnly(params) {
				t.Errorf(
					"%s: implement Draw(*rasm.Renderer) on the widget instead of a drawing adapter",
					files.Position(field.Pos()),
				)
			}

			for _, param := range params.List {
				typ := types.ExprString(param.Type)
				if strings.HasPrefix(path, "widgets/") && strings.EqualFold(typ, "*"+file.Name.Name) {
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

	if sel, selected := ptr.X.(*ast.SelectorExpr); selected {
		return sel.Sel.Name == "Renderer"
	}

	id, ok := ptr.X.(*ast.Ident)

	return ok && id.Name == "Renderer"
}
