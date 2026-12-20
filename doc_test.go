// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"crypto/sha256"
	"fmt"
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

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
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
	case "TestWidgetStructure", "TestWidgetPixels",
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

func TestWidgetPixels(t *testing.T) {
	golden := map[string]string{
		"breadcrumb":        "ff6bca257e0f20c8c1f07eb0d0f226d1d98cc9bfdafe269e0c21f887a71637d9",
		"dial":              "8b950bf447af86fda817651131e2ccf7c51aaba3781516fb42053d17328c8d03",
		"gizmo":             "880bab6d2a559bc4bf6fb38363eaee0649656c5d261729afe1c365c9b9bd2195",
		"grapheditor":       "a4ff0ede0da523c80a8d2af0d68aede9a66fd0d7eaaa9548e380e90c4953cc5e",
		"orientationcube":   "0de762548ac7fd1f8f239d8bc8c570497fbfb54ee98c9f39383c3daac87e7d06",
		"propertyinspector": "73dc1603f47c995311d3c7a660ff19341f5170fdfde1fde5e5402fc13a21c37f",
		"rangeslider":       "46a5a1419cd274e6e9aded3b1f6032047254c1d857e6326f0892bfc489e8c4c8",
		"reorderable":       "e20d2e40005470dbf739396032ffff804b769d051192fd7c2d50edcc891f2897",
		"taginput":          "5db0c8bd3ae56384d8ed4504338dc0820001c8f27c4dddf4244dd279798884d5",
		"toast":             "62579f3ac34fbb5bc0dad924e298a3154df882a0504bd30197ba90bff2f25bd4",
		"vectorscope":       "2c2d10b7b1627ea9ca443d70d4b17cf0cdb17bf14040dab7a74e37f2b4b4d163",
		"waveform":          "a2fe57565f781a52c1b6566e84acb0d20accc6ea59ec398440da3fd01392567b",
		"waveformmonitor":   "7f9dd5deaa05e7d3d1a75c4be0ab048f76af161121624f44711beca12f33f946",
		"xypad":             "8d004d386327821a043f669b53d808791b0e4a647b3d35473a907e85aded2e2c",
		"zoomview":          "a4785e557dbbb9ed11a5044515e00fbfc37db76a4911e0afe50e1a1358b395f8",
		"area":              "76dd380250d90956801df639ca28992ee0f43440a80111f611422f5384e6f131",
		"areaheader":        "d841e13656cd9b45836d8a83d7a2b3cf45deea1af556f18d1c3b537d9e6828e6",
		"autocomplete":      "11adfa323921db4528a7665aca153e541fef96dc67453a57ee6bcb0e5b4a099f",
		"badge":             "4a885480b62e8d06f477e67f5ab5e463fd8d2840fea282cff6f273decae4f351",
		"box":               "3bc0764ebc8a3a60b308e6fe763d2d0f570930d467e09dff791f119b246f467d",
		"button":            "a46cbfb0e4441343f645a6e74321efbe28ca1f341de6a73eb815f69ee51c721b",
		"canvas":            "65a7f7584d963e8e37feed14e5b0a4827efd18dd64e77e75bd698552171ce99c",
		"checkbox":          "54ecabca8278152bee4ab19c53d198c0f1da6c36a9697d0f6e3d4a144213135a",
		"codeeditor":        "9aa9b7e545288f0e5ff5c33cb52068303c5004218f72a62dd5f068e860bb7c74",
		"codeview":          "394132fe6305338dc9fc8b6100f5523bac04c23b495edafa78c006f8f4f2dcc4",
		"colorpicker":       "8d304eae791fc866b105a6fcf67b5ba7e4c6892c58dd9ca3ea02f206cd674783",
		"colorramp":         "ff164b552dcc0ba3e84fbcdc19d823c494e38bc10522e6ab1ea6825d4e644efe",
		"column":            "cbc369c02dca254649404c0d9aedb9b2319c1b3af8da77a52a4d8a2769242ffd",
		"curve":             "189ede8ba2e8ae951ac183323204bb954ff74eb61720e911eae4dfc834b3b37c",
		"curvemapping":      "c22b812833a0cab7019481e078b0f09e0986e23b0f9a4fe831589ed4fe98e683",
		"decorator":         "3544f0dc9700d9e73fe4effed493d22aee21e9207b1f8e30c6bd9ac06f1121fc",
		"diffview":          "f9f7ffd30f498926b6fa3bff282452ad74a03a8af8cb47307c560d3edbd46d9b",
		"disclosure":        "e6bde46be40a0c2c28df704f3e9456625e838d9f19c9ea55ff48eb8a42e4cab3",
		"dropdown":          "f7a4de992d8beef303e57925453bdd37768ce2204729e6cac345c8f7e43b8578",
		"enum":              "2827c29a6ee429f0d5df9992875c71e0507877d9621743103ab0ad9a70f21fa6",
		"eyedropper":        "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"filebrowser":       "5bed202d327c11ebc392afc75c349ab83a7c6c7a39c6d12ad731bbcd6c7a650c",
		"filelist":          "9809518e0da58956aa61dac9c6bfae69149c7939786df4037d97f64042692819",
		"frame":             "879225609273b74c4cfe2d94f47899eec3fe391c53c4eca814de37d109046a7e",
		"fsmenu":            "c31cd282c0253dd4bfd70f48f2befe7c7c5cdc474076ce95a47de38954ede547",
		"graphnode":         "87bd8313cb213963157fe603b21b29e33d773d3e36cdfb1aac92277925fd68a6",
		"grid":              "461d6685e1250cec137219800bf71b6b897ad00c3eded96f982c7642e4098f07",
		"gridview":          "bcad7f22b1ebf05c3d4c7a2fddaec01fff777f515477ce86417a567e3601f618",
		"histogram":         "dc84702a9944259d38b820f32878dba5f25ea1a50babe4b97f01b95edf775e70",
		"hotkey":            "7aade28df62dd72761cf779855d24a6aa46d2eb48a5672d4217abc05d67a1ae4",
		"hsvcircle":         "28648980934f196612f25d081c70a6ec7aac81cad05f3986c77459d82df42e27",
		"hsvsquare":         "16ba5cc65d6096e1d81c01b7e39a682494d345c41012893c08b57fffce5490eb",
		"huestrip":          "bc1210380a63d7c838ddc4c654e2a6155c07c9f69a28dc854b77bed9d21a74ef",
		"idselector":        "e3b1bbc3e38fb8dc14922b50fcbe738afddc9222ee9d97521de466e857db56a0",
		"image":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"label":             "76dd380250d90956801df639ca28992ee0f43440a80111f611422f5384e6f131",
		"list":              "1ff73555cb675e66502a9b337d6fb29ff7d366ca3bcec1390294c3cb5defcc99",
		"logview":           "4b6a87dc57e44f70aeab5c2cba80e2a5e22551a135390a80d3c365342b6c5421",
		"markdown":          "3fbdc2a421f4851dd0c12442cddb374af9faf4b082079a04528b0307be422508",
		"menu":              "8f32ade9e8fbc860c4a9f4f16b4e1bcee59d7a212d9a51f94087e67ca950bab0",
		"menubar":           "b00da1105643a8f86159f34ea6218cc242712a53d1fb4326add1e8d5dad85d69",
		"menubutton":        "19a91936eab4f3db69e839b28e814d68e2a9edca2507fc7e8551d8f9e2b9c0e9",
		"meter":             "ced2ab0d4d5611945c6d0771284641e264f277ffcb12685bff75ccd892804a26",
		"nodeeditor":        "87bd8313cb213963157fe603b21b29e33d773d3e36cdfb1aac92277925fd68a6",
		"normal":            "6ba9331a4ac530f45354a800fcfb67596e366640c184e00340beb68947290f29",
		"number":            "227037288637406801772f5316b9f6a42b4c3f949e649a592cca85bcdc344f1f",
		"panel":             "eef2d896b7762cfed68745c84ea86c5413b894a9d2729f44c48d4892c7f392d9",
		"panelbody":         "4eceaab8177df70fc4c31674f4e908c9c6d49144657f7be7363fcaeddee510fc",
		"pathfield":         "0a1daa2f4659ee7c928fa91681cacb105437dc05b0b46e14436211b7f5863e32",
		"pie":               "dd92bd658968f341b35234af439c2177cb3bc5efc01bc6f8b6ae5a208ff5abcc",
		"popover":           "4e20d0eb81b1917d595d091011a8ca7fdc20aa521501a6eebc698634c08d66d3",
		"popoverpanel":      "db3312f5ad1fb5d44597e8cdd63f7b513d6a9c6c109d17824b55edc90cf7a796",
		"progress":          "ced2ab0d4d5611945c6d0771284641e264f277ffcb12685bff75ccd892804a26",
		"radio":             "0faffb048c734f3877123c73ad19bfe0bdaa0582bbeaef909c8531b82d954964",
		"ramp":              "d5ee5f6191dcf74ed3ca481801c6646fa3a82ca1b4dce2735a6b00e60e3a9ad1",
		"richtext":          "ce3c2a742134c2a33b6a24b4ac1c6f7d5b5ed72506e16ac6c77ff0bd8c6005b7",
		"row":               "50c8c3bb2661b9e67fc1e744ad3f15e1c0102231a06d9e11cb05eee980312364",
		"screen":            "0d99bd827736b0a05c485250250c0a699bb0278594aec3af2854861e022c87f7",
		"screenmodal":       "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"scroll":            "76dd380250d90956801df639ca28992ee0f43440a80111f611422f5384e6f131",
		"scrollbar":         "3083c37db633c4daca1c2b42662e866a6b1e145f142d9ab15671800557acdb8f",
		"search":            "4f40349588830410ee88bc930b1cecc0eccc5d56789fb31a511be081a41ba34f",
		"separator":         "7f682e34dd07cf22db19dafecbe72f8ad89fbfed1cb69200f7c9524eb0cc4e49",
		"sidebar":           "abb89891ff3bf094f39ff14557cff35d8e66106118e33e08a58e59e2dea31c2f",
		"sidetabs":          "649ac0f1128539ca375a9f3b893d0bbe82d847190d11b5175a24679159112235",
		"slider":            "fbcc9f1e6f8aa7fdb14617346f2235b6a309f7aa852ceae673a625e7b969642e",
		"split":             "40e3d4f830e7603c7d3aa647fc042356baf22b29e9d2bdcfd854b2ab0049e39c",
		"swatch":            "8f3b27e0809e7af64586c5a7765bd83f613bd116c6c985490c9e751033e26416",
		"table":             "ba6a18d54314cdfbb32a1dcfba6a0e729068a466107547d0be0c2dfc5da3b9d6",
		"tabs":              "5473c9382573eeff97c4fa8f0b130e02f39ed2222dd31f44dd6cfaf5f5009e3f",
		"text":              "6269eeab8705f083d33265839ee7e9cda2341d1cc938a62d09ea50155a87fd65",
		"textarea":          "1d46e6455255a7b880d8116918f7b893bba62ea0413457bf797cd0b8551978b8",
		"timeline":          "19722f05599cf6dd493743c2314e49cf6ce44524dc4a6c6f84e01cf44230b406",
		"toggle":            "94d41d172fe52182ed40a1490f32277ffe657cbd8e5c64a070382ccdcb31c990",
		"tree":              "7cb9cfa6f8a6f320146ea70fc24cda8d4fd7949b5c201189b58498db889bd475",
		"valuestrip":        "516e1c0e2f0b2a02848eb8130a979ffb1efe213484262722992a341f146a68d4",
		"vectorfield":       "390266f11817c9486e6dbe716e09a9f68eb31cf4e64d60be9147c6fb38b70637",
		"video":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"viewport":          "ba3a4ff050cb99c92a259f20baa9d67771f870267238d064d28c335dc0e4e206",
		"virtuallist":       "b4941c8c5b6f861c4736089200805f6b728c6b3e25697017e276394fe72bfe12",
	}

	for _, w := range widgetSamples(t) {
		name := widgetName(w)
		t.Run(name, func(t *testing.T) {
			ctx := coretest.Bind(sampleRoot(w))
			defer ctx.Free()
			defer ctx.Root.Free()
			frame := gpu.NewRaster(widgetWidth, widgetHeight)
			ctx.Render(frame, widgetWidth, widgetHeight, true)
			checkModal(t, w, frame)
			got := fmt.Sprintf("%x", sha256.Sum256(frame.Image().Pix))
			require.Equal(t, golden[name], got)
		})
		delete(golden, name)
	}
	require.Empty(t, golden)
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
	t.Run("BenchmarkCoverage", func(t *testing.T) {
		samples := map[string]bool{}

		for _, w := range widgetSamples(t) {
			name := widgetName(w)
			require.False(t, samples[name], "duplicate benchmark for %s", name)
			samples[name] = true
			kit.BaseOf(w).Free()
		}

		for _, dir := range dirs {
			require.True(
				t,
				samples[filepath.Base(dir)],
				"add %s to widgetSamples for BenchmarkWidget and TestWidgetPixels",
				dir,
			)
		}
		require.Len(t, samples, len(dirs))
	})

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
