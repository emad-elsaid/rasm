// Explicit feature imports provide widget classes without registration.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/editors"
	"github.com/emad-elsaid/bui-go/ui/media"
	"github.com/emad-elsaid/bui-go/ui/menus"
	"github.com/emad-elsaid/bui-go/ui/nodes"
	"github.com/emad-elsaid/bui-go/ui/popover"
	"github.com/emad-elsaid/bui-go/ui/screen"
	"github.com/emad-elsaid/bui-go/ui/views"
	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/stretchr/testify/require"
)

func TestFeatureImportsOpenColorPicker(t *testing.T) {
	root := ui.Column()
	ctx := coretest.Bind(root)
	cp := popover.ColorPicker("c", ui.Color{0.2, 0.4, 0.6, 1}, popover.ColorPickerOpts{})
	root.Add(cp)
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	require.NotNil(t, popover.ColorPickerPart(ctx.Popup(0), "hex"))
}

func TestFeatureImportsBuildEveryFamily(t *testing.T) {
	body := func() *kit.Node { return widgets.Label("body", widgets.LabelOpts{}) }

	builders := map[string]func() *kit.Node{
		"button":   func() *kit.Node { return widgets.Button("b", widgets.ButtonOpts{}) },
		"label":    body,
		"number":   func() *kit.Node { return widgets.NumberField("n", 1, widgets.NumberOpts{}) },
		"text":     func() *kit.Node { return widgets.TextField("t", "v", widgets.TextOpts{}) },
		"textarea": func() *kit.Node { return widgets.TextArea("v", widgets.TextAreaOpts{}) },
		"checkbox": func() *kit.Node { return widgets.Checkbox("c", true, widgets.CheckOpts{}) },
		"dropdown": func() *kit.Node { return widgets.Dropdown("d", []string{"a", "b"}, "a", widgets.DropdownOpts{}) },
		"progress": func() *kit.Node { return widgets.Progress(0.5, widgets.ProgressOpts{}) },
		"toggle":   func() *kit.Node { return widgets.Toggle("t", true, widgets.CheckOpts{}) },
		"search":   func() *kit.Node { return widgets.SearchField("", widgets.TextOpts{}) },
		"hotkey":   func() *kit.Node { return widgets.HotkeyField("h", "", widgets.TextOpts{}) },
		"enum":     func() *kit.Node { return widgets.EnumRow("e", []string{"a", "b"}, "a", widgets.EnumOpts{}) },
		"swatch":   func() *kit.Node { return widgets.ColorSwatch("c", ui.Color{}, widgets.SwatchOpts{}) },
		"meter":    func() *kit.Node { return widgets.Meter(0.5, widgets.MeterOpts{}) },

		"menubutton": func() *kit.Node { return menus.MenuButton("m", []menus.MenuItem{{Text: "x"}}, menus.MenuButtonOpts{}) },
		"menubar":    func() *kit.Node { return menus.MenuBar(menus.MenuBarOpts{}) },
		"list": func() *kit.Node {
			return views.ListView([]string{"a", "b"}, 0, views.ListViewOpts{Icons: []string{"FILE", "FILE"}})
		},
		"tree": func() *kit.Node {
			root := views.NewTreeItem(
				"r",
				views.TreeItemOpts{Icon: "FILE"},
				views.NewTreeItem("c", views.TreeItemOpts{Icon: "FILE"}),
			)

			return views.TreeView([]*views.TreeItem{root}, views.TreeViewOpts{})
		},
		"menubar2": func() *kit.Node {
			return menus.MenuBar(
				menus.MenuBarOpts{},
				menus.MenuButton("File", []menus.MenuItem{{Text: "x"}}, menus.MenuButtonOpts{}),
			)
		},
		"filebrowser": func() *kit.Node { return views.FileBrowser("/tmp", views.FileBrowserOpts{}) },
		"colorpicker": func() *kit.Node { return popover.ColorPicker("c", ui.Color{}, popover.ColorPickerOpts{}) },
		"popover":     func() *kit.Node { return popover.Popover("p", popover.PopoverOpts{}, body()) },
		"panel":       func() *kit.Node { return ui.Panel("p", body()) },
		"tabs":        func() *kit.Node { return ui.Tabs([]ui.Tab{{Title: "a", Page: body()}}) },
		"sidetabs": func() *kit.Node {
			return ui.SideTabs([]ui.SideTab{{Icon: "FILE", Title: "a", Page: body()}})
		},

		"image":      func() *kit.Node { return media.Image("", media.ImageOpts{}) },
		"video":      func() *kit.Node { return media.Video("", media.VideoOpts{}) },
		"nodeeditor": func() *kit.Node { return nodes.NodeEditor(nil, nodes.NodeEditorOpts{}) },
		"colorramp":  func() *kit.Node { return editors.ColorRamp(nil, editors.ColorRampOpts{}) },
		"histogram":  func() *kit.Node { return editors.Histogram([]float64{1, 2}, editors.HistogramOpts{}) },
		"normalball": func() *kit.Node { return editors.NormalBall("n", [3]float64{0, 0, 1}, editors.NormalBallOpts{}) },
		"screen": func() *kit.Node {
			return screen.Screen(screen.ScreenOpts{}, screen.Area("Viewport", body(), screen.AreaOpts{}))
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			app := ui.NewAppWith(name, [2]int{480, 320}, ui.AppOpts{})
			defer app.Close()
			require.NotPanics(t, func() {
				app.Add(build())
				require.NotZero(t, app.Render(480, 320, true))
			})
		})
	}
}
