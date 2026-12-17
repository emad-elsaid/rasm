// Explicit feature imports provide widget classes without registration.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"reflect"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/templates"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/emad-elsaid/bui-go/kit/widgets/media"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/stretchr/testify/require"
)

func TestWidgetMethodBoundaries(t *testing.T) {
	for _, tc := range []struct {
		widget kit.Widget
		absent []string
	}{
		{(*kit.Label)(nil), []string{"SetRows", "SetValue", "SetIconOn", "SetEmboss", "SetLive"}},
		{(*controls.Button)(nil), []string{"SetRows", "SetTextValue", "SetIconOn", "SetBold", "SetValue"}},
		{(*controls.Checkbox)(nil), []string{"SetIcon", "SetMin", "SetText"}},
		{(*text.Textarea)(nil), []string{"SetMask", "SetPlaceholder", "SetLive", "SetIcon"}},
		{(*text.Hotkey)(nil), []string{"SetMask", "SetPlaceholder", "SetLive"}},
		{(*lists.List)(nil), []string{"SetPrecision", "SetStep", "SetMin", "SetScrollX"}},
		{(*menus.Dropdown)(nil), []string{"SetInteger", "SetSuffix", "SetMax"}},
		{(*panel.Panel)(nil), []string{"SetValue", "SetDefault", "SetRows"}},
		{(*meter.Meter)(nil), []string{"SetPrecision", "SetSuffix", "SetInteger"}},
		{(*kit.Frame)(nil), []string{"SetSpacing", "SetAlign", "SetIcon"}},
	} {
		typ := reflect.TypeOf(tc.widget)
		t.Run(typ.Elem().Name(), func(t *testing.T) {
			for _, name := range tc.absent {
				_, found := typ.MethodByName(name)
				require.False(t, found, "%v promotes %s", typ, name)
			}
		})
	}
}

func requireComponentOwners(t *testing.T, w kit.Widget, value reflect.Value) {
	t.Helper()

	for field := range value.Type().Fields() {
		if !field.Anonymous || field.Type.Kind() != reflect.Struct || field.Type == reflect.TypeFor[kit.Base]() {
			continue
		}
		part := value.FieldByIndex(field.Index)
		if field.Type.Name() == "component" && field.Type.PkgPath() == reflect.TypeFor[kit.Base]().PkgPath() {
			require.Equal(t, reflect.ValueOf(w.BaseWidget()).Pointer(), part.FieldByName("owner").Pointer(),
				"%T must initialize %s", w, value.Type())
			continue
		}
		requireComponentOwners(t, w, part)
	}
}

func TestFeatureImportsOpenColorPicker(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	cp := colorpicker.NewColorSwatch("c", kit.Color{0.2, 0.4, 0.6, 1}, colorpicker.SwatchOpts{})
	root.Add(cp)
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	picker := kit.As[*colorpicker.ColorPicker](ctx.Popup(0))
	require.NotNil(t, picker)
	require.NotNil(t, picker.Hex)
}

func TestFeatureImportsBuildEveryFamily(t *testing.T) {
	body := func() kit.Widget { return kit.NewLabel("body", kit.LabelOpts{}) }

	builders := map[string]func() kit.Widget{
		"button":   func() kit.Widget { return controls.NewButton("b", controls.ButtonOpts{}) },
		"label":    body,
		"number":   func() kit.Widget { return number.NewNumberField("n", 1, number.NumberOpts{}) },
		"text":     func() kit.Widget { return text.NewTextField("t", "v", text.TextOpts{}) },
		"textarea": func() kit.Widget { return text.NewTextArea("v", text.TextAreaOpts{}) },
		"checkbox": func() kit.Widget { return controls.NewCheckbox("c", true, controls.CheckOpts{}) },
		"dropdown": func() kit.Widget { return menus.NewDropdown("d", []string{"a", "b"}, "a", menus.DropdownOpts{}) },
		"progress": func() kit.Widget { return meter.NewProgress(0.5, meter.ProgressOpts{}) },
		"toggle":   func() kit.Widget { return controls.NewToggle("t", true, controls.CheckOpts{}) },
		"search":   func() kit.Widget { return text.NewSearchField("", text.TextOpts{}) },
		"hotkey":   func() kit.Widget { return text.NewHotkeyField("h", "", text.TextOpts{}) },
		"enum":     func() kit.Widget { return menus.NewEnumRow("e", []string{"a", "b"}, "a", menus.EnumOpts{}) },
		"swatch":   func() kit.Widget { return colorpicker.NewColorSwatch("c", kit.Color{}, colorpicker.SwatchOpts{}) },
		"meter":    func() kit.Widget { return meter.NewMeter(0.5, meter.MeterOpts{}) },

		"menubutton": func() kit.Widget {
			return menus.NewMenuButton("m", []menus.MenuItem{{Text: "x"}}, menus.MenuButtonOpts{})
		},
		"menubar": func() kit.Widget { return menus.NewMenuBar(menus.MenuBarOpts{}) },
		"list": func() kit.Widget {
			return lists.NewListView([]string{"a", "b"}, 0, lists.ListViewOpts{Icons: []string{"FILE", "FILE"}})
		},
		"tree": func() kit.Widget {
			root := lists.NewTreeItemWith(
				"r",
				lists.TreeItemOpts{Icon: "FILE"},
				lists.NewTreeItemWith("c", lists.TreeItemOpts{Icon: "FILE"}),
			)

			return lists.NewTreeView([]*lists.TreeItem{root}, lists.TreeViewOpts{})
		},
		"menubar2": func() kit.Widget {
			return menus.NewMenuBar(
				menus.MenuBarOpts{},
				menus.NewMenuButton("File", []menus.MenuItem{{Text: "x"}}, menus.MenuButtonOpts{}),
			)
		},
		"filebrowser": func() kit.Widget { return filebrowser.NewFileBrowser("/tmp", filebrowser.FileBrowserOpts{}) },
		"colorpicker": func() kit.Widget { return colorpicker.NewColorSwatch("c", kit.Color{}, colorpicker.SwatchOpts{}) },
		"popover":     func() kit.Widget { return menus.NewPopoverButton("p", menus.PopoverOpts{}, body()) },
		"panel":       func() kit.Widget { return panel.NewPanel("p", body()) },
		"tabs":        func() kit.Widget { return panel.NewTabsWith([]panel.Tab{{Title: "a", Page: body()}}) },
		"sidetabs": func() kit.Widget {
			return panel.NewSideTabs([]panel.SideTab{{Icon: "FILE", Title: "a", Page: body()}})
		},

		"image":      func() kit.Widget { return media.NewImageWith("", media.ImageOpts{}) },
		"video":      func() kit.Widget { return media.NewVideoWith("", media.VideoOpts{}) },
		"nodeeditor": func() kit.Widget { return nodeedit.NewNodeEditorWith(nil, nodeedit.NodeEditorOpts{}) },
		"colorramp":  func() kit.Widget { return templates.NewColorRamp(nil, templates.ColorRampOpts{}) },
		"histogram":  func() kit.Widget { return coloreditors.NewHistogramView([]float64{1, 2}, coloreditors.HistogramOpts{}) },
		"normalball": func() kit.Widget {
			return coloreditors.NewNormalBall("n", [3]float64{0, 0, 1}, coloreditors.NormalBallOpts{})
		},
		"screen": func() kit.Widget {
			return screen.NewScreenWith(screen.ScreenOpts{}, screen.NewAreaWith("Viewport", body(), screen.AreaOpts{}))
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			app := app.NewAppWith(name, [2]int{480, 320}, app.AppOpts{})
			defer app.Close()
			require.NotPanics(t, func() {
				w := build()
				requireComponentOwners(t, w, reflect.ValueOf(w).Elem())
				require.Same(t, w, app.Add(w))
				require.Same(t, w, app.Root.Child(0))
				require.Same(t, app.Root, w.BaseWidget().ParentWidget())
				require.NotZero(t, app.Render(480, 320, true))
			})
		})
	}
}
