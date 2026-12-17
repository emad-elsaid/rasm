// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWidgetStructure(t *testing.T) {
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
			checkWidgetFiles(t, dir, typ.Obj().Name(), scope.Lookup("Opt") != nil)
			checkWidgetTypes(t, scope, widget, typ.Obj().Name())
			checkWidgetParameters(t, scope, sig, widget)
		})
	}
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
