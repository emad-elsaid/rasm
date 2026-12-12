// Imports only ui: every widget family must have its classes without any registration.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	"github.com/stretchr/testify/require"
)

func TestOnlyUIImportOpensColorPicker(t *testing.T) {
	root := ui.Column(ui.StackOpts{})
	ctx := coretest.Bind(root)
	cp := ui.ColorPicker("c", ui.Color{0.2, 0.4, 0.6, 1}, ui.ColorPickerOpts{})
	root.Add(cp)
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	require.NotNil(t, ui.ColorPickerPart(ctx.Popup(0), "hex"))
}

func TestOnlyUIImportBuildsEveryFamily(t *testing.T) {
	body := func() *kit.Node { return ui.Label("body", ui.LabelOpts{}) }
	builders := map[string]func() *kit.Node{
		"button":     func() *kit.Node { return ui.Button("b", ui.ButtonOpts{}) },
		"label":      body,
		"number":     func() *kit.Node { return ui.NumberField("n", 1, ui.NumberOpts{}) },
		"text":       func() *kit.Node { return ui.TextField("t", "v", ui.TextOpts{}) },
		"textarea":   func() *kit.Node { return ui.TextArea("v", ui.TextAreaOpts{}) },
		"checkbox":   func() *kit.Node { return ui.Checkbox("c", true, ui.CheckOpts{}) },
		"dropdown":   func() *kit.Node { return ui.Dropdown("d", []string{"a", "b"}, "a", ui.DropdownOpts{}) },
		"progress":   func() *kit.Node { return ui.Progress(0.5, ui.ProgressOpts{}) },
		"toggle":     func() *kit.Node { return ui.Toggle("t", true, ui.CheckOpts{}) },
		"search":     func() *kit.Node { return ui.SearchField("", ui.TextOpts{}) },
		"hotkey":     func() *kit.Node { return ui.HotkeyField("h", "", ui.TextOpts{}) },
		"enum":       func() *kit.Node { return ui.EnumRow("e", []string{"a", "b"}, "a", ui.EnumOpts{}) },
		"swatch":     func() *kit.Node { return ui.ColorSwatch("c", ui.Color{}, ui.SwatchOpts{}) },
		"meter":      func() *kit.Node { return ui.Meter(0.5, ui.MeterOpts{}) },
		"menubutton": func() *kit.Node { return ui.MenuButton("m", []ui.MenuItem{{Text: "x"}}, ui.MenuButtonOpts{}) },
		"menubar":    func() *kit.Node { return ui.MenuBar(ui.MenuBarOpts{}) },
		"list": func() *kit.Node {
			return ui.ListView([]string{"a", "b"}, 0, ui.ListViewOpts{Icons: []string{"FILE", "FILE"}})
		},
		"tree": func() *kit.Node {
			root := ui.NewTreeItem("r", ui.TreeItemOpts{Icon: "FILE"}, ui.NewTreeItem("c", ui.TreeItemOpts{Icon: "FILE"}))
			return ui.TreeView([]*ui.TreeItem{root}, ui.TreeViewOpts{})
		},
		"menubar2": func() *kit.Node {
			return ui.MenuBar(ui.MenuBarOpts{}, ui.MenuButton("File", []ui.MenuItem{{Text: "x"}}, ui.MenuButtonOpts{}))
		},
		"filebrowser": func() *kit.Node { return ui.FileBrowser("/tmp", ui.FileBrowserOpts{}) },
		"colorpicker": func() *kit.Node { return ui.ColorPicker("c", ui.Color{}, ui.ColorPickerOpts{}) },
		"popover":     func() *kit.Node { return ui.Popover("p", ui.PopoverOpts{}, body()) },
		"panel":       func() *kit.Node { return ui.Panel("p", ui.PanelOpts{}, body()) },
		"tabs":        func() *kit.Node { return ui.Tabs([]ui.Tab{{Title: "a", Page: body()}}, ui.TabsOpts{}) },
		"sidetabs": func() *kit.Node {
			return ui.SideTabs([]ui.SideTab{{Icon: "FILE", Title: "a", Page: body()}}, ui.TabsOpts{})
		},
		"image":      func() *kit.Node { return ui.Image("", ui.ImageOpts{}) },
		"video":      func() *kit.Node { return ui.Video("", ui.VideoOpts{}) },
		"nodeeditor": func() *kit.Node { return ui.NodeEditor(nil, ui.NodeEditorOpts{}) },
		"colorramp":  func() *kit.Node { return ui.ColorRamp(nil, ui.ColorRampOpts{}) },
		"histogram":  func() *kit.Node { return ui.Histogram([]float64{1, 2}, ui.HistogramOpts{}) },
		"normalball": func() *kit.Node { return ui.NormalBall("n", [3]float64{0, 0, 1}, ui.NormalBallOpts{}) },
		"screen": func() *kit.Node {
			return ui.Screen(ui.ScreenOpts{}, ui.Area("Viewport", body(), ui.AreaOpts{}))
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			app := ui.NewApp(name, [2]int{480, 320}, ui.AppOpts{})
			defer app.Close()
			require.NotPanics(t, func() {
				app.Add(build())
				require.NotZero(t, app.Render(480, 320, true))
			})
		})
	}
}
