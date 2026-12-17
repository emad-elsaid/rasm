// Explicit feature imports provide widget classes without registration.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"reflect"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/histogram"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/image"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/normal"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
	"github.com/emad-elsaid/bui-go/kit/widgets/video"
	"github.com/stretchr/testify/require"
)

func TestWidgetMethodBoundaries(t *testing.T) {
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
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	cp := swatch.New("c", kit.Color{0.2, 0.4, 0.6, 1}, swatch.Opt{})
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
	body := func() kit.Widget { return label.New("body", label.Opt{}) }

	builders := map[string]func() kit.Widget{
		"button":   func() kit.Widget { return button.New("b", button.Opt{}) },
		"label":    body,
		"number":   func() kit.Widget { return number.New("n", 1, number.Opt{}) },
		"text":     func() kit.Widget { return text.New("t", "v", text.Opt{}) },
		"textarea": func() kit.Widget { return textarea.New("v", textarea.Opt{}) },
		"checkbox": func() kit.Widget { return checkbox.New("c", true, checkbox.Opt{}) },
		"dropdown": func() kit.Widget { return dropdown.New("d", []string{"a", "b"}, "a", dropdown.Opt{}) },
		"progress": func() kit.Widget { return progress.New(0.5, progress.Opt{}) },
		"toggle":   func() kit.Widget { return toggle.New("t", true, toggle.Opt{}) },
		"search":   func() kit.Widget { return search.New("", search.Opt{}) },
		"hotkey":   func() kit.Widget { return hotkey.New("h", "", hotkey.Opt{}) },
		"enum":     func() kit.Widget { return enum.New("e", []string{"a", "b"}, "a", enum.Opt{}) },
		"swatch":   func() kit.Widget { return swatch.New("c", kit.Color{}, swatch.Opt{}) },
		"meter":    func() kit.Widget { return meter.New(0.5, meter.Opt{}) },

		"menubutton": func() kit.Widget {
			return menubutton.New("m", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{})
		},
		"menubar": func() kit.Widget { return menubar.New(menubar.Opt{}) },
		"list": func() kit.Widget {
			return list.New([]string{"a", "b"}, 0, list.Opt{Icons: []string{"FILE", "FILE"}})
		},
		"tree": func() kit.Widget {
			root := tree.Item(
				"r",
				tree.TreeItemOpts{Icon: "FILE"},
				tree.Item("c", tree.TreeItemOpts{Icon: "FILE"}),
			)

			return tree.New([]*tree.TreeItem{root}, tree.Opt{})
		},
		"menubar2": func() kit.Widget {
			return menubar.New(
				menubar.Opt{},
				menubutton.New("File", []menu.MenuItem{{Text: "x"}}, menubutton.Opt{}),
			)
		},
		"filebrowser": func() kit.Widget { return filebrowser.New("/tmp", filebrowser.Opt{}) },
		"colorpicker": func() kit.Widget { return swatch.New("c", kit.Color{}, swatch.Opt{}) },
		"popover":     func() kit.Widget { return popover.New("p", popover.Opt{}, body()) },
		"panel":       func() kit.Widget { return panel.New("p", panel.Opt{}, body()) },
		"tabs":        func() kit.Widget { return tabs.New([]tabs.Tab{{Title: "a", Page: body()}}, tabs.Opt{}) },
		"sidetabs": func() kit.Widget {
			return sidetabs.New([]sidetabs.SideTab{{Icon: "FILE", Title: "a", Page: body()}}, sidetabs.Opt{})
		},

		"image":      func() kit.Widget { return image.New("", image.Opt{}) },
		"video":      func() kit.Widget { return video.New("", video.Opt{}) },
		"nodeeditor": func() kit.Widget { return nodeeditor.New(nodeeditor.Opt{}) },
		"colorramp":  func() kit.Widget { return colorramp.New(nil, colorramp.Opt{}) },
		"histogram":  func() kit.Widget { return histogram.New([]float64{1, 2}, histogram.Opt{}) },
		"normalball": func() kit.Widget {
			return normal.New("n", [3]float64{0, 0, 1}, normal.Opt{})
		},
		"screen": func() kit.Widget {
			return screen.New(screen.Opt{}, area.New("Viewport", body(), area.Opt{}))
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
