// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	stdimage "image"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/diffview"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/orientationcube"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/panelbody"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/pie"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/propertyinspector"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/ramp"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/screenmodal"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	"github.com/emad-elsaid/rasm/widgets/selectionmenu"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/taginput"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/toast"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/emad-elsaid/rasm/widgets/waveform"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
	"github.com/emad-elsaid/rasm/widgets/xypad"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"
)

const module = "github.com/emad-elsaid/rasm"

const widgetWidth, widgetHeight = 256, 192

func TestDrawTree(t *testing.T) {
	golden := map[string]string{
		"breadcrumb":        "1c6d5800f64ae9333caf91a903a6f294de485530e6bfdc858ca5337e68856a08",
		"dial":              "8b950bf447af86fda817651131e2ccf7c51aaba3781516fb42053d17328c8d03",
		"gizmo":             "880bab6d2a559bc4bf6fb38363eaee0649656c5d261729afe1c365c9b9bd2195",
		"grapheditor":       "a4ff0ede0da523c80a8d2af0d68aede9a66fd0d7eaaa9548e380e90c4953cc5e",
		"orientationcube":   "0de762548ac7fd1f8f239d8bc8c570497fbfb54ee98c9f39383c3daac87e7d06",
		"propertyinspector": "481a1745f5fb6693166cf6e6594f6eacf649a60077d1da0b7a0d56b9d5cacf8f",
		"rangeslider":       "46a5a1419cd274e6e9aded3b1f6032047254c1d857e6326f0892bfc489e8c4c8",
		"reorderable":       "b720d93e807441a2b8faf0acc77fc05fdba2edb5ce84f1006b89c06286f138a0",
		"taginput":          "5db0c8bd3ae56384d8ed4504338dc0820001c8f27c4dddf4244dd279798884d5",
		"divider":           "5db1cc9d122e82015a7279a5117494982d563aa92898f4b28e70a361c02cc667",
		"tooltip":           "15fd8628ba9bb174c710eedad7f54ee47dac1fa557ec96f81d6a99032a5b118f",
		"toast":             "ab5be00e409562d92d9d4f3a46b03b72adeb9ff413f77b9b11d1e3534d45da7e",
		"vectorscope":       "2c2d10b7b1627ea9ca443d70d4b17cf0cdb17bf14040dab7a74e37f2b4b4d163",
		"waveform":          "a2fe57565f781a52c1b6566e84acb0d20accc6ea59ec398440da3fd01392567b",
		"waveformmonitor":   "7f9dd5deaa05e7d3d1a75c4be0ab048f76af161121624f44711beca12f33f946",
		"xypad":             "8d004d386327821a043f669b53d808791b0e4a647b3d35473a907e85aded2e2c",
		"zoomview":          "a4785e557dbbb9ed11a5044515e00fbfc37db76a4911e0afe50e1a1358b395f8",
		"area":              "5cf3198eabafbc86f39299e19be93179385be0235e6fcc22b6ac53c6c59ac8f1",
		"areaheader":        "a93732a7e8cb1fd3e36e2928b282e74e15febafea6fccdf4c3b823ded1dd531f",
		"autocomplete":      "11adfa323921db4528a7665aca153e541fef96dc67453a57ee6bcb0e5b4a099f",
		"badge":             "4a885480b62e8d06f477e67f5ab5e463fd8d2840fea282cff6f273decae4f351",
		"box":               "0374460787aa657201add4f8dc5d72573baed139136f1d9d8234ce92b2d844f1",
		"button":            "a46cbfb0e4441343f645a6e74321efbe28ca1f341de6a73eb815f69ee51c721b",
		"canvas":            "65a7f7584d963e8e37feed14e5b0a4827efd18dd64e77e75bd698552171ce99c",
		"checkbox":          "54ecabca8278152bee4ab19c53d198c0f1da6c36a9697d0f6e3d4a144213135a",
		"codeeditor":        "9aa9b7e545288f0e5ff5c33cb52068303c5004218f72a62dd5f068e860bb7c74",
		"codeview":          "13c6b5aef0b48ffaf755c420e32cf8d679d6c4c2ebae66539abc3f2844a66163",
		"colorpicker":       "8d304eae791fc866b105a6fcf67b5ba7e4c6892c58dd9ca3ea02f206cd674783",
		"colorramp":         "ff164b552dcc0ba3e84fbcdc19d823c494e38bc10522e6ab1ea6825d4e644efe",
		"column":            "20609c7b0eb8e71f686ee8ef0777f107093f674b50df59606fbbea08cef0ead4",
		"curve":             "189ede8ba2e8ae951ac183323204bb954ff74eb61720e911eae4dfc834b3b37c",
		"curvemapping":      "c22b812833a0cab7019481e078b0f09e0986e23b0f9a4fe831589ed4fe98e683",
		"decorator":         "3544f0dc9700d9e73fe4effed493d22aee21e9207b1f8e30c6bd9ac06f1121fc",
		"diffview":          "f9f7ffd30f498926b6fa3bff282452ad74a03a8af8cb47307c560d3edbd46d9b",
		"disclosure":        "8a4fb5225f43db2c169e8ca3f62bd8b5250a09292bdfddfad176e263833dd20f",
		"dropdown":          "f7a4de992d8beef303e57925453bdd37768ce2204729e6cac345c8f7e43b8578",
		"enum":              "2827c29a6ee429f0d5df9992875c71e0507877d9621743103ab0ad9a70f21fa6",
		"eyedropper":        "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"filebrowser":       "5bed202d327c11ebc392afc75c349ab83a7c6c7a39c6d12ad731bbcd6c7a650c",
		"filelist":          "9809518e0da58956aa61dac9c6bfae69149c7939786df4037d97f64042692819",
		"flex":              "90a57fc33aa00025e40cfefc7c8dc65d521634eee7e01aec1c68efe0bf79b433",
		"frame":             "879225609273b74c4cfe2d94f47899eec3fe391c53c4eca814de37d109046a7e",
		"fsmenu":            "c31cd282c0253dd4bfd70f48f2befe7c7c5cdc474076ce95a47de38954ede547",
		"graphnode":         "b7c5faed0a5cadbf086ed5673f66a4dc0d91c4ecb1cc2a6d9e4890c6f7ad27f7",
		"grid":              "678153168338e24c2d2916c1106fdf71259633e8a934c275d133ccfa9c483abe",
		"gridview":          "bcad7f22b1ebf05c3d4c7a2fddaec01fff777f515477ce86417a567e3601f618",
		"histogram":         "dc84702a9944259d38b820f32878dba5f25ea1a50babe4b97f01b95edf775e70",
		"hotkey":            "7aade28df62dd72761cf779855d24a6aa46d2eb48a5672d4217abc05d67a1ae4",
		"hsvcontrol":        "28648980934f196612f25d081c70a6ec7aac81cad05f3986c77459d82df42e27",
		"idselector":        "e3b1bbc3e38fb8dc14922b50fcbe738afddc9222ee9d97521de466e857db56a0",
		"image":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"text":              "5cf3198eabafbc86f39299e19be93179385be0235e6fcc22b6ac53c6c59ac8f1",
		"list":              "1ff73555cb675e66502a9b337d6fb29ff7d366ca3bcec1390294c3cb5defcc99",
		"logview":           "4b6a87dc57e44f70aeab5c2cba80e2a5e22551a135390a80d3c365342b6c5421",
		"markdown":          "59ed60d311b6c6bc37ee164cbeb6d4f84cb69291ab7bb019babf7b674f8d1c82",
		"menu":              "8f32ade9e8fbc860c4a9f4f16b4e1bcee59d7a212d9a51f94087e67ca950bab0",
		"menubar":           "b00da1105643a8f86159f34ea6218cc242712a53d1fb4326add1e8d5dad85d69",
		"menubutton":        "19a91936eab4f3db69e839b28e814d68e2a9edca2507fc7e8551d8f9e2b9c0e9",
		"meter":             "ced2ab0d4d5611945c6d0771284641e264f277ffcb12685bff75ccd892804a26",
		"nodeeditor":        "b7c5faed0a5cadbf086ed5673f66a4dc0d91c4ecb1cc2a6d9e4890c6f7ad27f7",
		"normal":            "6ba9331a4ac530f45354a800fcfb67596e366640c184e00340beb68947290f29",
		"number":            "227037288637406801772f5316b9f6a42b4c3f949e649a592cca85bcdc344f1f",
		"panel":             "17f38513a644aba49778553a0825825d590edbf113120741f16134c493c9dd39",
		"panelbody":         "24a7c72b4fe2f3835ebc5491487f81574a636f720953946ced9c45e4adb330e7",
		"pathfield":         "0a1daa2f4659ee7c928fa91681cacb105437dc05b0b46e14436211b7f5863e32",
		"pie":               "dd92bd658968f341b35234af439c2177cb3bc5efc01bc6f8b6ae5a208ff5abcc",
		"popover":           "4e20d0eb81b1917d595d091011a8ca7fdc20aa521501a6eebc698634c08d66d3",
		"popoverpanel":      "65510e4f3df1d2b141ae34fe0d4dd199be59cf48449bc279b55783c3e9a0be65",
		"progress":          "ced2ab0d4d5611945c6d0771284641e264f277ffcb12685bff75ccd892804a26",
		"radio":             "0faffb048c734f3877123c73ad19bfe0bdaa0582bbeaef909c8531b82d954964",
		"ramp":              "d5ee5f6191dcf74ed3ca481801c6646fa3a82ca1b4dce2735a6b00e60e3a9ad1",
		"richtext":          "ce3c2a742134c2a33b6a24b4ac1c6f7d5b5ed72506e16ac6c77ff0bd8c6005b7",
		"row":               "da0b632fce33681b59102e3723820960332c380554afbb688ff9991a6e9159e6",
		"screen":            "0d99bd827736b0a05c485250250c0a699bb0278594aec3af2854861e022c87f7",
		"screenmodal":       "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"scroll":            "5cf3198eabafbc86f39299e19be93179385be0235e6fcc22b6ac53c6c59ac8f1",
		"scrollbar":         "3083c37db633c4daca1c2b42662e866a6b1e145f142d9ab15671800557acdb8f",
		"search":            "4f40349588830410ee88bc930b1cecc0eccc5d56789fb31a511be081a41ba34f",
		"selectionhandles":  "5901491a37facd1950448d6db48b8e16dabe9406b02cf1bef4e4f04c03bd9b38",
		"selectionmenu":     "a5a92b42b0309aca4bb397d139ae85d5b3d1e180b7af09671780a763b6d3f734",
		"separator":         "7f682e34dd07cf22db19dafecbe72f8ad89fbfed1cb69200f7c9524eb0cc4e49",
		"sidebar":           "dd5fef98a8ab399971f5978c23b535091614162225609c266bad9cbc638f535f",
		"sidetabs":          "f65eb96848194032bd06a7ef019a7fd42dae1997123acb77bb786ba61bf6877f",
		"slider":            "fbcc9f1e6f8aa7fdb14617346f2235b6a309f7aa852ceae673a625e7b969642e",
		"split":             "db5a3c43e15b1389e494c4e547b9ee9b56c6e3d6abc18d66c9264cae0d266a0f",
		"swatch":            "8f3b27e0809e7af64586c5a7765bd83f613bd116c6c985490c9e751033e26416",
		"table":             "ba6a18d54314cdfbb32a1dcfba6a0e729068a466107547d0be0c2dfc5da3b9d6",
		"tabs":              "00a5522336f7c80a8e93d686504f13ec1df403ba8f5683a7ded81aec5fd7a57d",
		"textfield":         "6269eeab8705f083d33265839ee7e9cda2341d1cc938a62d09ea50155a87fd65",
		"textarea":          "1d46e6455255a7b880d8116918f7b893bba62ea0413457bf797cd0b8551978b8",
		"timeline":          "1914d07dbf55209501e18f36daaea27423d5267be6aa9afd44a5f9575b3101f4",
		"toggle":            "94d41d172fe52182ed40a1490f32277ffe657cbd8e5c64a070382ccdcb31c990",
		"tree":              "7cb9cfa6f8a6f320146ea70fc24cda8d4fd7949b5c201189b58498db889bd475",
		"vectorfield":       "26d1cd63ca1ce65e23bcd67df2fc2cc6effe12aa8d9997f51da2c850a02e412d",
		"video":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"viewport":          "ba3a4ff050cb99c92a259f20baa9d67771f870267238d064d28c335dc0e4e206",
		"virtuallist":       "927460e3f310b416863cbfbe9182d542fdc14324603ef587cf606e8c46322b70",

		"hsvcontrol/Square":     "16ba5cc65d6096e1d81c01b7e39a682494d345c41012893c08b57fffce5490eb",
		"hsvcontrol/HueStrip":   "bc1210380a63d7c838ddc4c654e2a6155c07c9f69a28dc854b77bed9d21a74ef",
		"hsvcontrol/ValueStrip": "516e1c0e2f0b2a02848eb8130a979ffb1efe213484262722992a341f146a68d4",
	}

	check := func(name string, w rasm.Widget) {
		t.Run(name, func(t *testing.T) {
			ctx := coretest.Bind(sampleRoot(w))
			defer ctx.Free()
			defer ctx.Root.Free()

			frame := renderSample(t, ctx, widgetWidth, widgetHeight)
			checkModal(t, w, frame)

			got := fmt.Sprintf("%x", sha256.Sum256(frame.Image().Pix))
			require.Equal(t, golden[name], got)
		})
		delete(golden, name)
	}

	for _, w := range widgetSamples(t) {
		check(widgetName(w), w)
	}

	for name, mode := range map[string]hsvcontrol.Mode{
		"Square":     hsvcontrol.Square,
		"HueStrip":   hsvcontrol.HueStrip,
		"ValueStrip": hsvcontrol.ValueStrip,
	} {
		picker := rasm.Init(
			&colorpicker.ColorPicker{
				Swatch: rasm.Init(
					&swatch.Swatch{Label: text.Text{Text: "Color"}, Color: colors.Color{0.2, 0.5, 0.8, 1}},
				),
			},
		)
		check("hsvcontrol/"+name, rasm.Init(&hsvcontrol.HSVControl{Picker: picker, Mode: mode}))
	}

	require.Empty(t, golden)
}

func checkLayoutOwnership(tb testing.TB, kernel *types.Scope) {
	tb.Helper()

	require.Nil(tb, kernel.Lookup("Motion"))

	for _, typ := range []string{"Base", "Geom"} {
		target := types.NewPointer(kernel.Lookup(typ).Type())
		for _, name := range []string{"Weight", "weight", "Fixed", "Fill", "SetWeight", "SetFill", "SetShare", "Grow", "Shrink", "Basis"} {
			obj, _, _ := types.LookupFieldOrMethod(target, false, kernel.Lookup(typ).Pkg(), name)
			require.Nil(tb, obj, "%s exposes layout property %s", typ, name)
		}
	}

	geom, ok := kernel.Lookup("Geom").Type().Underlying().(*types.Struct)
	require.True(tb, ok)

	for field := range geom.Fields() {
		require.Contains(
			tb,
			[]string{"Reqw", "Reqh", "Clip", "HasClip"},
			field.Name(),
			"child layout belongs to the parent",
		)
	}

	for _, name := range []string{"CapRow", "CapColumn", "IsHorizontalStack", "StackLayout", "StackOpt", "InitStack", "PropWeight", "PropGrow", "animatedShare", "joinedGroup", "Region", "GeomPack", "GeomGrid", "GeomPlace", "GeomNone"} {
		require.Nil(tb, kernel.Lookup(name), "%s belongs to a layout widget", name)
	}
}

// Repeated placement belongs to Flex unless the widget owns a specialized
// coordinate system, grid, viewport or page selection.
func checkPlacementLoops(t *testing.T, file *ast.File) {
	t.Helper()

	switch file.Name.Name {
	case "flex", "area", "frame", "grid", "markdown", "nodeeditor", "screen", "virtuallist", "timeline":
		return
	}

	ast.PreorderStack(file, nil, func(node ast.Node, parents []ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Arrange" {
			return true
		}

		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != "rasm" {
			return true
		}

		for _, parent := range parents {
			switch parent.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				t.Fatal("use Flex to place a sequence of children")
			}
		}

		return true
	})
}

func TestBase_BaseWidget(t *testing.T) {
	const root = "widgets"

	demos, err := filepath.Glob("docs/examples/*/*/widget.go")
	require.NoError(t, err)

	load := widgetImporter(t, demos)
	absent := map[string][]string{
		"number":   {"Slider", "DragMode", "DragOrig", "DragMods", "DragStart", "DragX0"},
		"slider":   {"Slider", "Number", "HoverIndex", "DragMode", "DragOrig", "DragMods", "DragStart", "DragX0"},
		"scroll":   {"Rows", "SetRows"},
		"column":   {"Vector", "Key"},
		"split":    {"Split"},
		"text":     {"SetRows", "SetValue", "SetIconOn", "SetEmboss", "SetLive"},
		"button":   {"SetRows", "SetTextValue", "SetIconOn", "SetBold", "SetValue"},
		"checkbox": {"SetIcon", "SetMin", "SetText"},
		"textarea": {"SetMask", "SetPlaceholder", "SetLive", "SetIcon"},
		"hotkey":   {"SetMask", "SetPlaceholder", "SetLive"},
		"list":     {"ConfigureModel", "SetPrecision", "SetStep", "SetMin", "SetScrollX"},
		"tree":     {"ConfigureModel", "List", "Items", "SetItems", "ItemText", "NoUndo", "Marks"},
		"table": {
			"ConfigureModel", "List", "Items", "SetItems", "ItemText", "NoUndo", "Marks",
			"SetMark", "SetSelMode", "SetIcons", "BeginRename", "ActiveEdit",
		},
		"dropdown": {"SetInteger", "SetSuffix", "SetMax"},
		"panel":    {"SetValue", "SetDefault", "SetRows"},
		"meter":    {"SetPrecision", "SetSuffix", "SetInteger"},
		"frame": {
			"SetSpacing", "SetAlign", "SetIcon",
			"InitLayout", "Managed", "DrawManaged", "HitManaged", "Place", "ChildSize",
		},
		"canvas":    {"InitLayout", "Managed", "DrawManaged", "HitManaged", "Place", "ChildSize"},
		"flex":      {"FlexLayout"},
		"separator": {"SetTooltip", "TooltipText"},
	}
	kernel := load(t, ".").Scope()

	checkLayoutOwnership(t, kernel)

	base := types.NewPointer(kernel.Lookup("Base").Type())
	for _, name := range []string{"Radius", "HasRadius", "SetRadius", "CtxRoot", "Shown", "NatW", "NatH", "NatGen"} {
		obj, _, _ := types.LookupFieldOrMethod(base, false, nil, name)
		require.Nil(t, obj, "Base exposes %s on every widget", name)
	}

	for _, name := range []string{"TextLine", "Caption", "LabelText", "TextInput", "FieldStyle", "NumericRange", "ChoiceItems", "IconItems", "HoverIndex", "RowCount", "TextTint", "Relief", "LeadingIcon", "WidgetSpec", "WidgetKind", "CapSplit", "Invalidate", "Relayout", "Stale", "IsHovered", "IsPressed", "CancelPress", "TeKey", "TeSelectWord", "ImeSetCaret", "EvCtrl", "EvAlt", "EvShift"} {
		require.Nil(t, kernel.Lookup(name), "unexpected kernel API %s", name)
	}

	draw, _, _ := types.LookupFieldOrMethod(
		types.NewPointer(kernel.Lookup("Renderer").Type()),
		false,
		nil,
		"DrawWidget",
	)
	require.Nil(t, draw, "paint with renderer primitives")

	widget, ok := kernel.Lookup("Widget").Type().Underlying().(*types.Interface)
	require.True(t, ok)
	checkWidgetTypes(t, kernel, widget, "Base")

	entries, err := os.ReadDir(root)
	require.NoError(t, err)

	var dirs []string

	for _, entry := range entries {
		require.NotEqual(t, ".go", filepath.Ext(entry.Name()), "move %s into a widget package", entry.Name())

		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}

	require.NotEmpty(t, dirs)
	t.Run("SampleCoverage", func(t *testing.T) {
		samples := map[string]bool{}

		for _, w := range widgetSamples(t) {
			name := widgetName(w)
			require.False(t, samples[name], "duplicate sample for %s", name)

			base := w.BaseWidget()
			w.Init()
			require.Same(t, w, base.Widget())
			require.Equal(t, name, strings.ReplaceAll(base.Type(), "_", ""), "widget identity: %T", w)

			require.Nil(t, base.Child(-1))
			require.Nil(t, base.Child(base.ChildCount()))

			for i := range base.ChildCount() {
				child := base.Child(i)
				require.NotNil(t, child)
				require.Same(t, base, rasm.BaseOf(child).Parent())
			}

			samples[name] = true

			base.Free()
		}

		for _, dir := range dirs {
			require.True(
				t,
				samples[filepath.Base(dir)],
				"add %s to widgetSamples for TestDrawTree",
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
			if filepath.Dir(dir) == root {
				checkWidgetDirectory(t, dir)
			}

			pkg := load(t, dir)
			require.Equal(t, name, pkg.Name())

			scope := pkg.Scope()

			if name == "nodeeditor" {
				for _, api := range []string{"Port", "Socket", "Sock", "NodeValue", "InputPort", "OutputPort"} {
					require.Nil(t, scope.Lookup(api), "graphnode owns %s", api)
				}
			}

			require.Nil(t, scope.Lookup("New"), "initialize a literal with Init")
			require.Nil(t, scope.Lookup("Opt"), "declare properties on the widget")

			typ := widgetType(t, pkg, widget)
			ptr := types.NewPointer(typ)
			checkWidgetOwnership(t, kernel, ptr)
			checkPrivateLayout(t, name, ptr)
			checkAbsentAPI(t, name, ptr, absent[name])
			checkWidgetFiles(t, dir, typ)
			checkWidgetTypes(t, scope, widget, typ.Obj().Name())
		})
	}
}

func ExampleContext() {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	ctx.Clipboard.Set("hello")
	fmt.Println(ctx.Clipboard.Get())

	// Output: hello
}

func ExampleContext_Bind() {
	rows := rasm.Init(&list.List{Items: []string{"Mail", "Notes"}})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{rows}})
	s := coretest.New(root, 320, 160)
	a11y.Install(s.Ctx)
	s.Frame()

	remove := s.Ctx.Bind("ctrl+n", func() { rows.SetValue(1) })
	s.Key("", "n", input.Ctrl)

	if selected := int(rows.ScalarValue()); selected >= 0 {
		fmt.Print(rows.ItemText(selected), " ")
	}

	remove()
	rows.ClearSelection()
	s.Key("", "n", input.Ctrl)
	fmt.Print(rows.ScalarValue(), " ")

	var request a11y.Request

	nodes, _ := a11y.Tree(s.Ctx, "")
	for _, node := range nodes {
		if node.Name == "Notes" {
			request = a11y.Request{ID: node.ID, Action: a11y.Click}

			break
		}
	}

	fmt.Print(a11y.Action(s.Ctx, &request), " ")
	root.Remove(rows)
	root.Add(rasm.Init(&list.List{Items: []string{"Mail", "Notes"}}))
	s.Frame()
	a11y.Tree(s.Ctx, "")
	fmt.Print(a11y.Action(s.Ctx, &request), " ")
	s.Close()

	next := coretest.New(root, 320, 160)

	defer next.Close()

	next.Frame()
	fmt.Println(root.Ctx() == next.Ctx)

	// Output: Notes -1 true false true
}

func checkAbsentAPI(t *testing.T, name string, ptr *types.Pointer, methods []string) {
	t.Helper()

	switch name {
	case "area", "column", "filebrowser", "gridview", "list", "nodeeditor", "reorderable", "split", "text", "tree":
		methods = append(methods, "Tooltip", "SetTooltip", "TooltipText", "HasHoverOverlay", "HoverOverlay")
	}

	for _, method := range methods {
		obj, _, _ := types.LookupFieldOrMethod(ptr, false, nil, method)
		require.Nil(t, obj, "%s promotes %s", name, method)
	}
}

func checkPrivateLayout(t *testing.T, name string, ptr *types.Pointer) {
	t.Helper()

	switch name {
	case "colorramp", "curvemapping", "idselector", "pathfield", "areaheader", "menubar",
		"breadcrumb", "panelbody", "taginput", "propertyinspector", "vectorfield", "toast":
	default:
		return
	}

	for _, name := range []string{
		"Align", "Spacing", "Padding", "SetAlign", "SetSpacing", "SetPadding",
		"Items", "SetItem", "Item", "FlexLayout", "ContainerGutters",
	} {
		obj, _, _ := types.LookupFieldOrMethod(ptr, false, nil, name)
		require.Nil(t, obj, "%s exposes internal layout through %s", ptr, name)
	}
}

func checkWidgetOwnership(t *testing.T, kernel *types.Scope, ptr *types.Pointer) {
	t.Helper()

	base := types.NewPointer(kernel.Lookup("Base").Type())
	want, _, _ := types.LookupFieldOrMethod(base, false, nil, "BaseWidget")
	got, _, _ := types.LookupFieldOrMethod(ptr, false, nil, "BaseWidget")
	require.Same(t, want, got, "%s must promote BaseWidget from rasm.Base", ptr)
}

func widgetImporter(t *testing.T, demos []string) func(*testing.T, string) *types.Package {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "-export", "-f", "{{.ImportPath}} {{.Export}}",
		"./widgets/...")

	for _, demo := range demos {
		cmd.Args = append(cmd.Args, "./"+filepath.ToSlash(filepath.Dir(demo)))
	}

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)

	archives := map[string]string{}

	for line := range strings.Lines(string(out)) {
		pkgPath, archive, _ := strings.Cut(strings.TrimSpace(line), " ")

		archives[pkgPath] = archive
	}

	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(archives[path])
	})

	return func(t *testing.T, dir string) *types.Package {
		t.Helper()

		pkg, err := imp.Import(path.Join(module, filepath.ToSlash(dir)))
		require.NoError(t, err, "loading %s", dir)

		return pkg
	}
}

func checkWidgetTypes(t *testing.T, scope *types.Scope, widget *types.Interface, want string) {
	t.Helper()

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

		switch want {
		case "Button", "Disclosure", "List", "Search", "SelectionHandles", "SelectionMenu",
			"Separator", "Swatch", "Text", "TextField":
			if typ.Exported() {
				require.Equal(t, want, name)
			}
		}

		if _, ok := typ.Type().Underlying().(*types.Struct); ok &&
			types.Implements(types.NewPointer(typ.Type()), widget) {
			found = append(found, name)
		}
	}

	require.Equal(t, []string{want}, found)
}

func checkConstructor(t *testing.T, fn *types.Func, widget types.Type) {
	t.Helper()

	name := fn.Name()
	require.False(t, strings.HasPrefix(name, "New"), "%s: use widget fields for variants", name)

	for result := range fn.Signature().Results().Variables() {
		require.False(
			t,
			types.Identical(result.Type(), types.NewPointer(widget)),
			"%s: initialize the widget in place",
			name,
		)
	}
}

func widgetType(t *testing.T, pkg *types.Package, widget *types.Interface) *types.Named {
	t.Helper()

	for _, name := range pkg.Scope().Names() {
		if strings.ToLower(name) != pkg.Name() {
			continue
		}

		obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || !obj.Exported() {
			continue
		}

		typ, ok := obj.Type().(*types.Named)
		require.True(t, ok)

		ptr := types.NewPointer(typ)
		require.True(t, types.Implements(ptr, widget), "%s is not a widget", ptr)

		method, indices, _ := types.LookupFieldOrMethod(ptr, false, nil, "Init")
		require.Len(t, indices, 1, "%s must define its own Init", ptr)

		fn, ok := method.(*types.Func)
		require.True(t, ok)
		require.Zero(t, fn.Signature().Params().Len())
		require.Zero(t, fn.Signature().Results().Len())

		receiver, ok := fn.Signature().Recv().Type().(*types.Pointer)
		require.True(t, ok)

		owner, ok := receiver.Elem().(*types.Named)
		require.True(t, ok)
		require.Same(t, typ, owner.Origin())

		return typ
	}

	t.Fatalf("no concrete widget in %s", pkg.Path())

	return nil
}

func checkWidgetDirectory(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	for _, entry := range entries {
		switch entry.Name() {
		case "widget.go", "widget_test.go", "widget_bench_test.go":
			require.True(t, entry.Type().IsRegular(), "expected regular file: %s", entry.Name())
		default:
			t.Errorf("unexpected widget file: %s", filepath.Join(dir, entry.Name()))
		}
	}
}

func checkWidgetFiles(t *testing.T, dir string, typ *types.Named) {
	t.Helper()

	name := typ.Obj().Name()
	files := token.NewFileSet()
	read := func(name string) *ast.File {
		f, err := parser.ParseFile(files, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		return f
	}
	w := read("widget.go")
	checkPlacementLoops(t, w)
	require.True(t, definesType(w, name), "define %s in widget.go", name)

	checkWidgetTests(t, read("widget_test.go"), "Test")
	checkWidgetTests(t, read("widget_bench_test.go"), "BenchmarkWidget")
	checkComponents(t, typ, w)
}

func definesType(file *ast.File, name string) bool {
	for node := range ast.Preorder(file) {
		if typ, ok := node.(*ast.TypeSpec); ok && typ.Name.Name == name {
			return true
		}
	}

	return false
}

func checkWidgetTests(t *testing.T, file *ast.File, entry string) {
	t.Helper()

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, entry) {
			continue
		}

		if entry == "BenchmarkWidget" && fn.Name.Name != entry {
			continue
		}

		if fn.Type.Params.NumFields() == 1 && fn.Body != nil && len(fn.Body.List) > 0 {
			return
		}
	}

	t.Fatalf("missing nonempty %s function in %s", entry, file.Name)
}

func checkComponents(t *testing.T, typ *types.Named, file *ast.File) {
	t.Helper()

	attached := map[string]bool{}

	for node := range ast.Preorder(file) {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			continue
		}

		if !strings.HasSuffix(types.ExprString(call.Fun), ".InitBase") {
			continue
		}

		owner := types.ExprString(call.Args[0])

		for _, arg := range call.Args[1:] {
			if name, ok := strings.CutPrefix(types.ExprString(arg), "&"+owner+"."); ok {
				attached[name] = true
			}
		}
	}

	fields, ok := typ.Underlying().(*types.Struct)
	require.True(t, ok)

	for field := range fields.Fields() {
		if !field.Embedded() {
			continue
		}

		part, ok := field.Type().(*types.Named)
		if !ok || part.Obj().Pkg() == nil {
			continue
		}

		method, indices, _ := types.LookupFieldOrMethod(part, true, part.Obj().Pkg(), "AttachTo")
		if method != nil {
			require.True(t, componentBound(field, indices, attached), "pass &%s to InitBase", field.Name())
		}
	}
}

func componentBound(field *types.Var, indices []int, attached map[string]bool) bool {
	if attached[field.Name()] {
		return true
	}

	for _, index := range indices[:len(indices)-1] {
		fields, ok := field.Type().Underlying().(*types.Struct)
		if !ok {
			return false
		}

		field = fields.Field(index)
		if attached[field.Name()] {
			return true
		}
	}

	return false
}

func renderSample(t *testing.T, ctx *rasm.Context, width, height int) *gpu.Raster {
	t.Helper()
	require.NoError(t, ctx.RD.TextResources().AddFont("monospace", 0, gomono.TTF))

	ctx.LayoutDirty = true

	raster := gpu.NewRaster(width, height)
	_, err := ctx.Render(raster, width, height, true)
	require.NoError(t, err)

	return raster
}

func sampleRoot(w rasm.Widget) rasm.Widget {
	switch v := w.(type) {
	case *graphnode.GraphNode:
		return rasm.Init(&nodeeditor.NodeEditor{Nodes: []*graphnode.GraphNode{v}})
	case *pie.Pie:
		v.Anim = 1
	}

	return w
}

func checkModal(t *testing.T, w rasm.Widget, raster *gpu.Raster) {
	t.Helper()

	ctx := rasm.BaseOf(w).Ctx()
	switch w.(type) {
	case *eyedropper.Eyedropper:
		var picked [3]float32

		ctx.BeginModal(rasm.Init(&eyedropper.Eyedropper{Pick: func(rgb [3]float32) { picked = rgb }}))
		ctx.Press(10, 10, 0)

		px := raster.Pixels()[10*widgetWidth+10]
		require.Equal(t, [3]float32{float32(px>>16&255) / 255, float32(px>>8&255) / 255, float32(px&255) / 255}, picked)
		require.Nil(t, ctx.Modal)
	case *screenmodal.ScreenModal:
		host := &splitPreview{}
		ctx.BeginModal(rasm.Init(&screenmodal.ScreenModal{Host: host}))
		ctx.Motion(45, 10, 0)
		require.Equal(t, 45, host.x)
		ctx.EndModal()
	}
}

type splitPreview struct{ x int }

func (p *splitPreview) PointerMove(e *input.Event) int {
	p.x = e.X

	return 1
}

func (p *splitPreview) Press(*input.Event) int {
	return 1
}

func (*splitPreview) Destroy() {}

func widgetName(w rasm.Widget) string {
	pkg, _, _ := strings.Cut(fmt.Sprintf("%T", w), ".")

	return strings.TrimPrefix(pkg, "*")
}

func widgetSamples(tb testing.TB) []rasm.Widget {
	tb.Helper()

	w := append(sampleInputs(tb), samplePanels()...)

	return append(w, sampleViews()...)
}

func sampleInputs(tb testing.TB) []rasm.Widget {
	tb.Helper()

	items := []string{"One", "Two", "Three"}
	content := func() *text.Text { return rasm.Init(&text.Text{Text: "Scene"}) }
	color := colors.Color{0.2, 0.5, 0.8, 1}

	return []rasm.Widget{
		rasm.Init(&area.Area{EditorName: "Scene", Body: content()}),
		rasm.Init(&areaheader.Areaheader{Content: []rasm.Widget{content()}}),
		rasm.Init(&autocomplete.Autocomplete{Text: "Cube"}),
		rasm.Init(&badge.Badge{Caption: text.Text{Text: "Ready"}}),
		rasm.Init(&box.Box{Content: []rasm.Widget{content()}}),
		rasm.Init(&breadcrumb.Breadcrumb{Path: items}),
		rasm.Init(&button.Button{Caption: text.Text{Text: "Open"}}),
		sampleCanvas(),
		rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Visible"}, Value: 1}),
		rasm.Init(&codeeditor.CodeEditor{Text: "package main"}),
		rasm.Init(&codeview.Codeview{Source: "package main"}),
		samplePicker(color),
		rasm.Init(&colorramp.ColorRamp{
			Initial: []colorramp.ColorStop{
				{Color: color},
				{Pos: 1, Color: colors.Color{1, 1, 1, 1}},
			},
		}),
		rasm.Init(&column.Column{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&curve.Curve{}),
		rasm.Init(&curvemapping.CurveMapping{Initial: []curvemapping.CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}}),
		rasm.Init(&decorator.Decorator{Value: 1}),
		rasm.Init(
			&dial.Dial{Label: text.Text{Text: "Rotation"}, Value: 45, Vmin: -180, Vmax: 180, Step: 5, Suffix: "°"},
		),
		rasm.Init(&diffview.DiffView{Patch: "@@ -1 +1 @@\n-old\n+new"}),
		rasm.Init(&disclosure.Disclosure{Title: text.Text{Text: "Scene"}, Content: []rasm.Widget{content()}}),
		rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: items, Initial: "Two"}),
		rasm.Init(&enum.Enum{Items: items, Initial: "Two"}),
		rasm.Init(&eyedropper.Eyedropper{}),
		sampleBrowser(tb.TempDir()),
		rasm.Init(&filelist.Filelist{}),
		rasm.Init(&flex.Flex{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&frame.Frame{Caption: text.Text{Text: "Scene"}, Content: []rasm.Widget{content()}}),
		rasm.Init(&fsmenu.Fsmenu{}),
		rasm.Init(&gizmo.Gizmo{Value: gizmo.Transform{}, Mode: gizmo.Bounds, Size: [3]float64{120, 80}}),
		sampleGraph(),
		rasm.Init(&graphnode.GraphNode{Label: text.Text{Text: "Source"}, Content: content()}),
		rasm.Init(&grid.Grid{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&gridview.Gridview{Tiles: []gridview.GridItem{{Label: "Scene", Color: &color}}}),
		rasm.Init(&histogram.Histogram{Bins: []float64{0.1, 0.3, 0.8, 0.4}}),
		rasm.Init(&hotkey.Hotkey{Label: "Save", Text: "Ctrl+S"}),
		rasm.Init(&hsvcontrol.HSVControl{Picker: samplePicker(color)}),
		rasm.Init(&idselector.IDSelector{
			Browse: dropdown.Dropdown{Items: items}, Name: textfield.TextField{Text: "Two"},
		}),
		sampleImage(),
		content(),
		rasm.Init(&list.List{Items: items, Value: 1}),
		sampleLog(),
		rasm.Init(&markdown.Markdown{Source: "**Scene** and `Cube`"}),
	}
}

func samplePanels() []rasm.Widget {
	actions := []rasm.MenuItem{{Text: "Open", Enabled: 1}, {Text: "Save", Enabled: 1}}
	content := func() *text.Text { return rasm.Init(&text.Text{Text: "Scene"}) }
	node := func() *graphnode.GraphNode {
		return rasm.Init(&graphnode.GraphNode{Label: text.Text{Text: "Source"}, Content: content()})
	}
	entry := func() *menubutton.Menubutton {
		return rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}})
	}
	body := content()
	preview := rasm.Init(&popoverpanel.PopoverPanel{Body: &body.Base})
	preview.Add(body)

	return []rasm.Widget{
		rasm.Init(&menu.Menu{Items: menu.FromSpec(actions)}),
		rasm.Init(&menubar.Menubar{Content: []rasm.Widget{entry()}}),
		entry(),
		rasm.Init(&meter.Meter{Value: 0.6}),
		rasm.Init(&nodeeditor.NodeEditor{Nodes: []*graphnode.GraphNode{node()}}),
		rasm.Init(&normal.Normal{Label: "Normal", Direction: [3]float64{0, 0, 1}}),
		rasm.Init(&number.Number{Label: text.Text{Text: "Size"}, Value: 42}),
		rasm.Init(&orientationcube.OrientationCube{Orientation: orientationcube.View{Yaw: 0.7, Pitch: 0.55}}),
		rasm.Init(&panel.Panel{Title: text.Text{Text: "Scene"}, Content: []rasm.Widget{content()}}),
		rasm.Init(&panelbody.PanelBody{Content: []rasm.Widget{content()}}),
		rasm.Init(&pathfield.PathField{Editor: textfield.TextField{Label: "File", Text: "scene.png"}}),
		rasm.Init(&pie.Pie{Context: &rasm.Context{PointerX: 128, PointerY: 96}, Items: actions}),
		rasm.Init(&popover.Popover{Caption: text.Text{Text: "Options"}, Content: []rasm.Widget{content()}}),
		preview,
		rasm.Init(&progress.Progress{Factor: 0.6}),
		rasm.Init(&propertyinspector.PropertyInspector{
			Fields: []propertyinspector.Field{
				{Name: "Width", Values: []float64{4, 8}},
				{Name: "Height", Values: []float64{3, 3}, Keyed: true},
			},
		}),
		rasm.Init(&radio.Radio{}),
		rasm.Init(&ramp.Ramp{}),
		rasm.Init(&rangeslider.RangeSlider{Label: text.Text{Text: "Playback"}, Low: 24, High: 96, Max: 120, Step: 1}),
		rasm.Init(&reorderable.Reorderable{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&richtext.Richtext{Runs: []richtext.Run{{Text: "Bold", Bold: true}, {Text: " and plain"}}}),
		rasm.Init(&row.Row{Content: []rasm.Widget{content(), content()}}),
	}
}

func sampleViews() []rasm.Widget {
	preview := rasm.Init(&text.Text{Text: "Preview", Align: rasm.AlignCenter})

	items := []string{"One", "Two", "Three"}
	content := func() *text.Text { return rasm.Init(&text.Text{Text: "Scene"}) }
	color := colors.Color{0.2, 0.5, 0.8, 1}
	region := func() *area.Area { return rasm.Init(&area.Area{EditorName: "Scene", Body: content()}) }
	tools := rasm.Init(&panel.Panel{Title: text.Text{Text: "Scene"}, Content: []rasm.Widget{content()}})

	return []rasm.Widget{
		rasm.Init(&screen.Screen{Areas: []*area.Area{region()}}),
		rasm.Init(&screenmodal.ScreenModal{Host: &splitPreview{}}),
		rasm.Init(&scroll.Scroll{Content: content()}),
		rasm.Init(&scrollbar.Scrollbar{}),
		rasm.Init(&search.Search{Text: "Cube"}),
		sampleHandles(),
		rasm.Init(&selectionmenu.SelectionMenu{Editor: rasm.Init(&textarea.Textarea{Text: "Scene"})}),
		rasm.Init(&separator.Separator{Line: true}),
		rasm.Init(&sidebar.Sidebar{Content: []rasm.Widget{tools}}),
		rasm.Init(&sidetabs.Sidetabs{Tabs: []sidetabs.SideTab{{Title: "Scene", Page: content()}}}),
		rasm.Init(&slider.Slider{Label: text.Text{Text: "Mix"}, Value: 0.6}),
		rasm.Init(&divider.Divider{}),
		rasm.Init(&split.Split{Left: content(), Right: content()}),
		rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Color"}, Color: color}),
		rasm.Init(&table.Table[string]{
			Columns: []table.Column[string]{{Title: "Name", Text: func(s string) string { return s }}},
			Data:    items,
		}),
		rasm.Init(&tabs.Tabs{Tabs: []tabs.Tab{{Title: "Scene", Page: content()}}}),
		rasm.Init(&taginput.TagInput{Initial: items}),
		rasm.Init(&textfield.TextField{Label: "Name", Text: "Cube"}),
		rasm.Init(&textarea.Textarea{Text: "One\nTwo\nThree"}),
		sampleTimeline(),
		rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("Save changes\nCtrl+S")}),
		rasm.Init(&toast.Toast{Message: text.Text{Text: "Saved"}, Duration: -1}),
		rasm.Init(&toggle.Toggle{Label: text.Text{Text: "Enabled"}, Value: 1}),
		rasm.Init(&tree.Tree{Roots: []*tree.Node{{Label: "Scene"}}}),
		rasm.Init(&vectorfield.VectorField{
			Title:  text.Text{Text: "XYZ"},
			Fields: []number.Number{{Value: 1}, {Value: 2}, {Value: 3}},
		}),
		rasm.Init(&vectorscope.Vectorscope{Input: coretest.SampleFrame()}),
		sampleVideo(),
		rasm.Init(&viewport.Viewport{
			Fallback: func(rd *rasm.Renderer, r stdimage.Rectangle, _ error) {
				r.Min.X += rd.Pad()

				r.Max.X -= rd.Pad()
				rasm.Arrange(preview, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rd)
				rasm.DrawTree(preview, rd)
			},
		}),
		rasm.Init(&virtuallist.VirtualList{Count: 1000, Build: func(int) rasm.Widget { return content() }}),
		rasm.Init(&waveform.Waveform{Samples: []float32{0, 0.2, -0.9, 0.7, -0.3, 0.1, 0}}),
		rasm.Init(&waveformmonitor.WaveformMonitor{Input: coretest.SampleFrame()}),
		rasm.Init(&xypad.XYPad{Label: text.Text{Text: "Position"}, XValue: 0.4, YValue: 0.6}),
		rasm.Init(&zoomview.ZoomView{Content: sampleImage()}),
	}
}

func samplePicker(color colors.Color) *colorpicker.ColorPicker {
	s := rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Color"}, Color: color})

	return rasm.Init(&colorpicker.ColorPicker{Swatch: s})
}

func sampleGraph() rasm.Widget {
	w := rasm.Init(&grapheditor.GraphEditor{})
	w.SetKeys(
		[]grapheditor.Keyframe{{Time: 0.1, Value: 0.2, Out: grapheditor.Point{Time: 0.3}}, {Time: 0.9, Value: 0.8}},
	)

	return w
}

func sampleBrowser(dir string) rasm.Widget {
	w := rasm.Init(&filebrowser.Filebrowser{Directory: dir})
	w.SetSearch("missing-asset")

	for child := range w.Children() {
		if field, ok := child.(*textfield.TextField); ok {
			field.Text = "Assets"
		}
	}

	return w
}

func sampleImage() rasm.Widget {
	w := rasm.Init(&image.Image{ImageFit: rasm.FitContain})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleVideo() rasm.Widget {
	w := rasm.Init(&video.Video{Source: bytes.NewReader(nil), Paused: true, ImageFit: rasm.FitContain})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleCanvas() rasm.Widget {
	w := rasm.Init(&canvas.Canvas{})
	w.AddItem(
		&canvas.Item{
			ID:     1,
			Type:   canvas.ItemRect,
			Coords: []float32{10, 10, 80, 80},
			Fill:   [4]float32{1, 0, 0, 1},
		},
	)

	return w
}

func sampleLog() rasm.Widget {
	w := rasm.Init(&logview.LogView{})
	w.Append("Started", "Ready")

	return w
}

func sampleTimeline() rasm.Widget {
	w := rasm.Init(&timeline.Timeline{Rows: 2, Tracks: []timeline.Track{{Label: "Video", Height: 2}, {Label: "Audio"}}})
	w.SetEvents([]timeline.Event{{Start: 0.1, Duration: 0.5, Label: "Clip"}, {Track: 1, Start: 0.4}})
	w.SetCursor(0.3)

	return w
}

func sampleHandles() *selectionhandles.SelectionHandles {
	editor := rasm.Init(&textarea.Textarea{Text: "Scene"})
	editor.Ime().SetCaret(156, 80, 1, 20)
	editor.Ime().SetAnchor(rasm.Pixels(100, 80, 1, 20))

	return rasm.Init(&selectionhandles.SelectionHandles{Owner: editor})
}
