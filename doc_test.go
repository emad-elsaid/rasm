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
	"image/color"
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

type splitPreview struct{ x int }

const module = "github.com/emad-elsaid/rasm"

const widgetWidth, widgetHeight = 256, 192

func TestDrawTree(t *testing.T) {
	golden := map[string]string{
		"breadcrumb":        "84b3c551daea7ed7ead9aa46d72d794e39a9424d08acf7b0f65fb5dd9388fe66",
		"dial":              "07d8d9752f30a83dd4588dccaede3e6d19634403b4ff4fcb4139a4b1d908561d",
		"gizmo":             "c9fc4770708efee537657e1fee46d31290c159f01885dc1f3230b34e5a0f4f71",
		"grapheditor":       "888ce27fec3c1e44f1705c18c473f21eb5941f72da9301d7ca9ab43cc5f13def",
		"orientationcube":   "3700085ce533531e20c473a342c9cd00c7adf4987f2f447b805b3318150b9730",
		"propertyinspector": "e47433519699338f62b4a7248ddd9e1941887cd68e824ce5ac9d2cfd945da814",
		"rangeslider":       "f3d004e12e0d2acb742621f80660f92c4fd97f403a61b5b6df168a9edb15a15e",
		"reorderable":       "4b618a5335799d1c7b6d5e0b079283a1971cffc7c0349b6b4c7a0f6107e3c718",
		"taginput":          "08fa581381d87a681c2cffb222c437ee66909045aeab29f7b7755707601a50a2",
		"divider":           "ce21edc33f999a024a2655f0c200a86b256fe6b5bc927b0e53b90d3080980de6",
		"tooltip":           "3c8e13c3e83c66b33ae0f95b43c92c2c9d90ad15c255f6c8fd108a50f1b1900f",
		"toast":             "07467142320246ef5ca3d7c646a55e072a9fc0b9b0a43cf6bc3fe10314837d88",
		"vectorscope":       "4d98e2b5ee7b7e70661916329172786bf0a1a7ecf9909ed3efd9fee0538a1309",
		"waveform":          "a2fe57565f781a52c1b6566e84acb0d20accc6ea59ec398440da3fd01392567b",
		"waveformmonitor":   "5b9fbd89c10243c61e58062e75a04e415929ab1197aae0fad1b6f39fb0797f8e",
		"xypad":             "77f2a1b452c17fa0cd65214bcfce691f07f65cb3f7d1e8b876e16863b7b5e434",
		"zoomview":          "afcbfc227761c40556b59a09c9977418f9f3e908ac466b1eb9047f936ceffede",
		"area":              "c770b057fa3cc46468d4370b17b0ea119dde79c1c73952972208bd4914ba4df5",
		"areaheader":        "c7eca88b72810588ed274865ffcb4b70163d2e09b12beecd04515a8f54ed4f10",
		"autocomplete":      "4f06712043d9684a4f772bc3417f7ae564c9255eee35009f2d33d8c23933da5b",
		"badge":             "5887c898110401ab8e20d34b80151fc428c433d56b9ceb8e89b63ca1fa795f91",
		"box":               "e322cb6b9a2faf72e22880645954fcc806ab84f07d4b389adc9293f765633625",
		"button":            "3290a687069e96d1cb7ae56b5cc5fc43cba5d1869ed70f924aee7f927cb1c8f9",
		"canvas":            "65a7f7584d963e8e37feed14e5b0a4827efd18dd64e77e75bd698552171ce99c",
		"checkbox":          "a8db88a51ed2a23c23cfd1cf232e2a252acbd2518b88d0d25b740db9f75ecc71",
		"codeeditor":        "dcf88c050137b94ca888d44d25ef42a3225ed985277034769211411b872d2eda",
		"codeview":          "78b5ff2f92a89728813927112e6e9e6dfbc8088fd01a29b4945a95e5a28e803e",
		"colorpicker":       "160483150270bf5482a8c6fbf40fdb0628e30af149cfa5fdb2cb0db15f68e37b",
		"colorramp":         "a9a61eebf35c3cb633a20d0cf272e1e5eaadfef5ce5134933e569d58f9d04dd2",
		"column":            "59e41f6f3c6989074572134f9b6e8335d8b2746fc6a428869606e8a7d235f63c",
		"curve":             "1ec3923c3279c8d9d400523e59ec39bfc1b49a5117175bdb955b23844fee742f",
		"curvemapping":      "288f5276b3f036bad2fe0a254dc75b0c1d893cee4f7f3d2edc8cec6f7933c1de",
		"decorator":         "3544f0dc9700d9e73fe4effed493d22aee21e9207b1f8e30c6bd9ac06f1121fc",
		"diffview":          "a981e2aa89df4f4c7361bc9a28573ead289530a2b1658ef442fb8fdd8490fe8e",
		"disclosure":        "3aeb0c38519c26ab9beced6be0b73ab3259d2d6be6e9736174c1a9518cfdc2a8",
		"dropdown":          "9be03db7d93828db4e54c519a41c029e6c78593d23d8b4c99fb7842014271301",
		"enum":              "948aa9d1dd9b4324efd433e1afb04b1b3010f309472ea6264704e1c041fe5850",
		"eyedropper":        "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"filebrowser":       "936035f2384204a467e291cef5c317cf5ad58238f7112af18509caa46d6d500f",
		"filelist":          "c406f90f549c4bcfe125789777eb4c7009d343cb7311716470d4adfd6cdc7bcf",
		"flex":              "7b338e3b9200a5a4f60f8a472af26cb6ae84501712f7d65470ac9b30d52372c4",
		"frame":             "a3bffeeb66168bc7a0d40ab6be19956bc64b4e1c6cc3bfb444ecba851b4bb662",
		"fsmenu":            "feb98fda08e5b052cb0909293cb1728d502a86115456b46e165527cac59d8b34",
		"graphnode":         "17d6ff1eb434aac9a8bef571d860944188e588fb2bb49758ab5101d0d801f2a6",
		"grid":              "d395f657bf138b5c8322ae80f2fe51cc27a848e02596edb411e1b2b83fc77ad5",
		"gridview":          "9612d280846f67bf474d29d2a00abf4a76f32a6a19f8fc5c6f82e12fc139b11a",
		"histogram":         "d562e3f7407aa91fa1b1f4cb5c29fec7ec3d112bacb60e5f651b1efc1b6a887e",
		"hotkey":            "9d315c15d8149e7be23152a99f8bab9efa50a26b128ff520063ea97feeb9c630",
		"hsvcontrol":        "28648980934f196612f25d081c70a6ec7aac81cad05f3986c77459d82df42e27",
		"idselector":        "93bdf3a2e679fed196e33258039cfffbea5ab398b82403b710813c690789be68",
		"image":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"text":              "c770b057fa3cc46468d4370b17b0ea119dde79c1c73952972208bd4914ba4df5",
		"list":              "cd665cbf98668ebcc17d65dfb71355770e7dfd515136f00d7705567fdb3204e8",
		"logview":           "4bde9dec6d879c8aa1f3ff04a6aceaa52887b5cd4fe6c0ab67e24583ee097ca9",
		"markdown":          "d098eeabf793a01379b9ac1e79abd46e924da26e028a36be3f7197155a68b7a4",
		"menu":              "5759d1fc472bcbe7794eb720033e082efa0fe4eb7a77df9a1470999321f06de8",
		"menubar":           "ce32f0565e9be9af598120b3aafe4306d0064912213418244f195c6abc606593",
		"menubutton":        "b7f1ff1c727a80219537881605fc801c6ba150a3d949b6ed48ff2cd64fe8c11f",
		"meter":             "d9a1782951d11a16fb490490cd181caca9437da1d07c99ad249d7696a7e5cbda",
		"nodeeditor":        "17d6ff1eb434aac9a8bef571d860944188e588fb2bb49758ab5101d0d801f2a6",
		"normal":            "6ba9331a4ac530f45354a800fcfb67596e366640c184e00340beb68947290f29",
		"number":            "c79a7f79db62886424086e18bd2e34e3ce6b37eb389aaa1a7ce84d6f23fd1aaf",
		"panel":             "1ec24295be46aa17180337350a568c09091c5ba897f33eb421809c6e962f74f7",
		"panelbody":         "d16f4548ed2093a49258167a17f6064b6c343ad5eb5b255a1cd1818625eec66d",
		"pathfield":         "5d412ff5e97f22a4a1e6862f7487c03413c7f6858f4c2d9eeba6ce2ee4cb827d",
		"pie":               "87e4c1cd46341ba9d7bda0f01ede6be1b27cbd856e0d417eea1d40fec4cf8bdb",
		"popover":           "47574f71f6ba6d8d706dd0034fe8c2be74c3af0fa7525a1dd06ed1e0c345dad6",
		"popoverpanel":      "4dcc817cf687f10a2353f97774d414e6c7754eaba38f052def221226964d777e",
		"progress":          "d9a1782951d11a16fb490490cd181caca9437da1d07c99ad249d7696a7e5cbda",
		"radio":             "4094b7632be95fd7002931ddfd974da150086c8bc53c410d345315b41cf29db4",
		"ramp":              "132e1235b3069bf44bf709907df8beddacbc75952cb949bd3aef241433452df5",
		"richtext":          "6cbfddabf9c4b022403884f546bf324ca1be6a9e25a775c19f434f71d3496617",
		"row":               "eace515dc2971a249dc91f6fabfa0d6312f507f0bc85b7dd8a5213b5ba0e2daa",
		"screen":            "c80d887286ed0fd9a1d9c5d29b5842ee288f6243c418820ad4a6825854cd14b3",
		"screenmodal":       "20cac1a510254d59da42efdb0f7da52e1ada97f088c73419bfd81de0b9bd174f",
		"scroll":            "c97c3cf59e40f91fc364e1e0a11a424245c70021c61b4ab10957fadea5f39493",
		"scrollbar":         "3083c37db633c4daca1c2b42662e866a6b1e145f142d9ab15671800557acdb8f",
		"search":            "fd948f4cf404ef18cc56b1e9a87d51b12d8095811634e4d1e5bb4af65e3f10af",
		"selectionhandles":  "7d8da8d43fc937398651ada5cd7aa0cfb444b89a9c72e3297eab2741ff90b25f",
		"selectionmenu":     "2b5f7cc5596a1ecf3bad1866c32f40fbdcae0c64503406e8e62ac01a3ee34d4e",
		"separator":         "7f682e34dd07cf22db19dafecbe72f8ad89fbfed1cb69200f7c9524eb0cc4e49",
		"sidebar":           "52b675f7f04eae3c1204e1f477660b2307e8d13e8510a7ac947ad2a6da0a01b4",
		"sidetabs":          "1e6c1e5e2b1f48d8f881f17d152ff34979939639075a52bc2d331f48420592ad",
		"slider":            "4291f3276cba805f77bfc6680520dd89d16fe24d378e31e6bce6e65316fb02c0",
		"split":             "b7fba923f5acfdfe5d615af2bbad1e14da38f689ed5730641db417bce59a8e91",
		"swatch":            "e0c357db729a2c1ee433314d40ce4958cd6adc64dfdeb774e4823c0bc24a2aa1",
		"table":             "b8dff76b0f89f096b027eed7b0b6c4f3073faed76429e27df799ee69c4d64c06",
		"tabs":              "1b4959ae3702a3f525fe4b273c0db8f78307769c8b4f3652fffb01350d7da973",
		"textfield":         "36c3c26f12edc4f522ce511a8570242fb16c04973a80c3c899524d490e5d09fe",
		"textarea":          "74530a490a2f416d23bcd42f10076a8813206635adb4a538e8be04310c2cacfe",
		"timeline":          "b054c4672534caddcc2c4a9b993b3e262cd334694ee01860d63a5663ad8c8085",
		"toggle":            "47f95ee96421fc08add64c7aede0ce14de4beb8f960bf29406957e355ce92813",
		"tree":              "14b69ab1300ad4ef37415bd2c1a8a448f7a3f1b55a7571b38c6bb12da6a30e77",
		"vectorfield":       "cfca645a7c651b44736cf1b3dc6ba4071ac1d74f4af0008c17f325a5de388822",
		"video":             "881598105bbaf75519b045183084f4cc40b1f056e92faaba7dd5ef335b4a1684",
		"viewport":          "0763e079c0dca54fcf69b97b120d8697a9f54d34bf30b3a91ac598af5ed3f105",
		"virtuallist":       "b3417c8513ac5ca317791f9be5d7719af69e590bce7772ff1a2a516ea144addc",

		"hsvcontrol/Square":     "16ba5cc65d6096e1d81c01b7e39a682494d345c41012893c08b57fffce5490eb",
		"hsvcontrol/HueStrip":   "bc1210380a63d7c838ddc4c654e2a6155c07c9f69a28dc854b77bed9d21a74ef",
		"hsvcontrol/ValueStrip": "516e1c0e2f0b2a02848eb8130a979ffb1efe213484262722992a341f146a68d4",
	}

	check := func(name string, w rasm.Widget) {
		t.Run(name, func(t *testing.T) {
			ctx := coretest.Bind(sampleRoot(w))
			defer ctx.Free()
			defer ctx.Root().Free()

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
					&swatch.Swatch{Label: text.Text{String: "Color"}, Color: colors.Color{0.2, 0.5, 0.8, 1}},
				),
			},
		)
		check("hsvcontrol/"+name, rasm.Init(&hsvcontrol.HSVControl{Picker: picker, Mode: mode}))
	}

	require.Empty(t, golden)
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
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }
	blue := colors.Color{0.2, 0.5, 0.8, 1}

	return []rasm.Widget{
		rasm.Init(&area.Area{EditorName: "Scene", Body: content()}),
		rasm.Init(&areaheader.Areaheader{Content: []rasm.Widget{content()}}),
		rasm.Init(&autocomplete.Autocomplete{Text: "Cube"}),
		rasm.Init(&badge.Badge{String: "Ready"}),
		rasm.Init(&box.Box{Content: []rasm.Widget{content()}}),
		rasm.Init(&breadcrumb.Breadcrumb{Path: items}),
		rasm.Init(&button.Button{String: "Open"}),
		sampleCanvas(),
		rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Visible"}, Value: 1}),
		rasm.Init(&codeeditor.CodeEditor{Text: "package main"}),
		rasm.Init(&codeview.Codeview{Source: "package main"}),
		samplePicker(blue),
		rasm.Init(&colorramp.ColorRamp{
			Initial: []colorramp.ColorStop{
				{Color: blue},
				{Pos: 1, Color: colors.Color{1, 1, 1, 1}},
			},
		}),
		rasm.Init(&column.Column{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&curve.Curve{}),
		rasm.Init(&curvemapping.CurveMapping{Initial: []curvemapping.CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}}),
		rasm.Init(&decorator.Decorator{Value: 1}),
		rasm.Init(
			&dial.Dial{Label: text.Text{String: "Rotation"}, Value: 45, Vmin: -180, Vmax: 180, Step: 5, Suffix: "°"},
		),
		rasm.Init(&diffview.DiffView{Patch: "@@ -1 +1 @@\n-old\n+new"}),
		rasm.Init(&disclosure.Disclosure{Title: text.Text{String: "Scene"}, Content: []rasm.Widget{content()}}),
		rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: items, Initial: "Two"}),
		rasm.Init(&enum.Enum{Items: items, Initial: "Two"}),
		rasm.Init(&eyedropper.Eyedropper{}),
		sampleBrowser(tb.TempDir()),
		rasm.Init(&filelist.Filelist{}),
		rasm.Init(&flex.Flex{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&frame.Frame{String: "Scene", Content: []rasm.Widget{content()}}),
		rasm.Init(&fsmenu.Fsmenu{}),
		rasm.Init(&gizmo.Gizmo{Value: gizmo.Transform{}, Mode: gizmo.Bounds, Size: [3]float64{120, 80}}),
		sampleGraph(),
		rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "Source"}, Content: content()}),
		rasm.Init(&grid.Grid{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&gridview.Gridview{Tiles: []gridview.GridItem{{Label: "Scene", Color: new(blue.NRGBA())}}}),
		rasm.Init(&histogram.Histogram{Bins: []float64{0.1, 0.3, 0.8, 0.4}}),
		rasm.Init(&hotkey.Hotkey{Label: "Save", Text: "Ctrl+S"}),
		rasm.Init(&hsvcontrol.HSVControl{Picker: samplePicker(blue)}),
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
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }
	node := func() *graphnode.GraphNode {
		return rasm.Init(&graphnode.GraphNode{Label: text.Text{String: "Source"}, Content: content()})
	}
	entry := func() *menubutton.Menubutton {
		return rasm.Init(&menubutton.Menubutton{String: "File"})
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
		rasm.Init(&number.Number{Label: text.Text{String: "Size"}, Value: 42}),
		rasm.Init(&orientationcube.OrientationCube{Orientation: orientationcube.View{Yaw: 0.7, Pitch: 0.55}}),
		rasm.Init(&panel.Panel{Title: text.Text{String: "Scene"}, Content: []rasm.Widget{content()}}),
		rasm.Init(&panelbody.PanelBody{Content: []rasm.Widget{content()}}),
		rasm.Init(&pathfield.PathField{Editor: textfield.TextField{Label: "File", Text: "scene.png"}}),
		rasm.Init(&pie.Pie{Context: &rasm.Context{PointerX: 128, PointerY: 96}, Items: actions}),
		rasm.Init(&popover.Popover{String: "Options", Content: []rasm.Widget{content()}}),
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
		rasm.Init(&rangeslider.RangeSlider{Label: text.Text{String: "Playback"}, Low: 24, High: 96, Max: 120, Step: 1}),
		rasm.Init(&reorderable.Reorderable{Content: []rasm.Widget{content(), content()}}),
		rasm.Init(&richtext.Richtext{Runs: []richtext.Run{{Text: "Bold", Bold: true}, {Text: " and plain"}}}),
		rasm.Init(&row.Row{Content: []rasm.Widget{content(), content()}}),
	}
}

func sampleViews() []rasm.Widget {
	preview := rasm.Init(&text.Text{String: "Preview", Align: rasm.AlignCenter})

	items := []string{"One", "Two", "Three"}
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }
	blue := colors.Color{0.2, 0.5, 0.8, 1}
	region := func() *area.Area { return rasm.Init(&area.Area{EditorName: "Scene", Body: content()}) }
	tools := rasm.Init(&panel.Panel{Title: text.Text{String: "Scene"}, Content: []rasm.Widget{content()}})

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
		rasm.Init(&slider.Slider{Label: text.Text{String: "Mix"}, Value: 0.6}),
		rasm.Init(&divider.Divider{}),
		rasm.Init(&split.Split{Left: content(), Right: content()}),
		rasm.Init(&swatch.Swatch{Label: text.Text{String: "Color"}, Color: blue}),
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
		rasm.Init(&toast.Toast{Message: text.Text{String: "Saved"}, Duration: -1}),
		rasm.Init(&toggle.Toggle{Label: text.Text{String: "Enabled"}, Value: 1}),
		rasm.Init(&tree.Tree{Roots: []*tree.Node{{Label: "Scene"}}}),
		rasm.Init(&vectorfield.VectorField{
			Title:  text.Text{String: "XYZ"},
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
		rasm.Init(&xypad.XYPad{Label: text.Text{String: "Position"}, XValue: 0.4, YValue: 0.6}),
		rasm.Init(&zoomview.ZoomView{Content: sampleImage()}),
	}
}

func samplePicker(c colors.Color) *colorpicker.ColorPicker {
	s := rasm.Init(&swatch.Swatch{Label: text.Text{String: "Color"}, Color: c})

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
			Fill:   color.NRGBA{255, 0, 0, 255},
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
