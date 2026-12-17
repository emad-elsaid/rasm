// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"reflect"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestLeafOptionsArity(t *testing.T) {
	tests := []struct {
		name                    string
		omitted, zero, multiple func() kit.Widget
	}{
		{
			"Label",
			func() kit.Widget { return kit.NewLabel("hi") },
			func() kit.Widget { return kit.NewLabel("hi", kit.LabelOpts{}) },
			func() kit.Widget { return kit.NewLabel("hi", kit.LabelOpts{}, kit.LabelOpts{}) },
		},
		{
			"Separator",
			func() kit.Widget { return kit.NewSeparator() },
			func() kit.Widget { return kit.NewSeparator(kit.SeparatorOpts{}) },
			func() kit.Widget { return kit.NewSeparator(kit.SeparatorOpts{}, kit.SeparatorOpts{}) },
		},
		{
			"Spacer",
			func() kit.Widget { return kit.NewSpacer() },
			func() kit.Widget { return kit.NewSpacer(kit.Opts{}) },
			func() kit.Widget { return kit.NewSpacer(kit.Opts{}, kit.Opts{}) },
		},
		{
			"Progress",
			func() kit.Widget { return meter.NewProgress(0.4) },
			func() kit.Widget { return meter.NewProgress(0.4, meter.ProgressOpts{}) },
			func() kit.Widget { return meter.NewProgress(0.4, meter.ProgressOpts{}, meter.ProgressOpts{}) },
		},
		{
			"Button",
			func() kit.Widget { return controls.NewButton("hi") },
			func() kit.Widget { return controls.NewButton("hi", controls.ButtonOpts{}) },
			func() kit.Widget { return controls.NewButton("hi", controls.ButtonOpts{}, controls.ButtonOpts{}) },
		},
		{
			"IconButton",
			func() kit.Widget { return controls.NewIconButton("") },
			func() kit.Widget { return controls.NewIconButton("", controls.IconButtonOpts{}) },
			func() kit.Widget {
				return controls.NewIconButton("", controls.IconButtonOpts{}, controls.IconButtonOpts{})
			},
		},
		{
			"Checkbox",
			func() kit.Widget { return controls.NewCheckbox("x", true) },
			func() kit.Widget { return controls.NewCheckbox("x", true, controls.CheckOpts{}) },
			func() kit.Widget { return controls.NewCheckbox("x", true, controls.CheckOpts{}, controls.CheckOpts{}) },
		},
		{
			"Toggle",
			func() kit.Widget { return controls.NewToggle("x", true) },
			func() kit.Widget { return controls.NewToggle("x", true, controls.CheckOpts{}) },
			func() kit.Widget { return controls.NewToggle("x", true, controls.CheckOpts{}, controls.CheckOpts{}) },
		},
		{
			"Decorator",
			func() kit.Widget { return controls.NewDecorator(true) },
			func() kit.Widget { return controls.NewDecorator(true, controls.CheckOpts{}) },
			func() kit.Widget { return controls.NewDecorator(true, controls.CheckOpts{}, controls.CheckOpts{}) },
		},
		{
			"NumberField",
			func() kit.Widget { return number.NewNumberField("x", 2) },
			func() kit.Widget { return number.NewNumberField("x", 2, number.NumberOpts{}) },
			func() kit.Widget { return number.NewNumberField("x", 2, number.NumberOpts{}, number.NumberOpts{}) },
		},
		{
			"Int",
			func() kit.Widget { return number.NewInt("x", 2) },
			func() kit.Widget { return number.NewInt("x", 2, number.NumberOpts{}) },
			func() kit.Widget { return number.NewInt("x", 2, number.NumberOpts{}, number.NumberOpts{}) },
		},
		{
			"Num",
			func() kit.Widget { return number.NewNum("x", 2) },
			func() kit.Widget { return number.NewNum("x", 2, number.NumberOpts{}) },
			func() kit.Widget { return number.NewNum("x", 2, number.NumberOpts{}, number.NumberOpts{}) },
		},
		{
			"NumberSlider",
			func() kit.Widget { return number.NewNumberSlider("x", 0.4) },
			func() kit.Widget { return number.NewNumberSlider("x", 0.4, number.NumberOpts{}) },
			func() kit.Widget { return number.NewNumberSlider("x", 0.4, number.NumberOpts{}, number.NumberOpts{}) },
		},
		{
			"TextField",
			func() kit.Widget { return text.NewTextField("x", "value") },
			func() kit.Widget { return text.NewTextField("x", "value", text.TextOpts{}) },
			func() kit.Widget { return text.NewTextField("x", "value", text.TextOpts{}, text.TextOpts{}) },
		},
		{
			"SearchField",
			func() kit.Widget { return text.NewSearchField("value") },
			func() kit.Widget { return text.NewSearchField("value", text.TextOpts{}) },
			func() kit.Widget { return text.NewSearchField("value", text.TextOpts{}, text.TextOpts{}) },
		},
		{
			"HotkeyField",
			func() kit.Widget { return text.NewHotkeyField("x", "value") },
			func() kit.Widget { return text.NewHotkeyField("x", "value", text.TextOpts{}) },
			func() kit.Widget { return text.NewHotkeyField("x", "value", text.TextOpts{}, text.TextOpts{}) },
		},
		{
			"TextArea",
			func() kit.Widget { return text.NewTextArea("value") },
			func() kit.Widget { return text.NewTextArea("value", text.TextAreaOpts{}) },
			func() kit.Widget { return text.NewTextArea("value", text.TextAreaOpts{}, text.TextAreaOpts{}) },
		},
		{
			"Dropdown",
			func() kit.Widget { return menus.NewDropdown("x", []string{"a", "b"}, "b") },
			func() kit.Widget { return menus.NewDropdown("x", []string{"a", "b"}, "b", menus.DropdownOpts{}) },
			func() kit.Widget {
				return menus.NewDropdown("x", []string{"a", "b"}, "b", menus.DropdownOpts{}, menus.DropdownOpts{})
			},
		},
		{
			"EnumRow",
			func() kit.Widget { return menus.NewEnumRow("x", []string{"a", "b"}, "b") },
			func() kit.Widget { return menus.NewEnumRow("x", []string{"a", "b"}, "b", menus.EnumOpts{}) },
			func() kit.Widget {
				return menus.NewEnumRow("x", []string{"a", "b"}, "b", menus.EnumOpts{}, menus.EnumOpts{})
			},
		},
		{
			"ColorSwatch",
			func() kit.Widget { return colorpicker.NewColorSwatch("x", kit.Color{}) },
			func() kit.Widget { return colorpicker.NewColorSwatch("x", kit.Color{}, colorpicker.SwatchOpts{}) },
			func() kit.Widget {
				return colorpicker.NewColorSwatch("x", kit.Color{}, colorpicker.SwatchOpts{}, colorpicker.SwatchOpts{})
			},
		},
		{
			"Meter",
			func() kit.Widget { return meter.NewMeter(0.4) },
			func() kit.Widget { return meter.NewMeter(0.4, meter.MeterOpts{}) },
			func() kit.Widget { return meter.NewMeter(0.4, meter.MeterOpts{}, meter.MeterOpts{}) },
		},
		{
			"Scrollbar",
			func() kit.Widget { return kit.NewScrollbar() },
			func() kit.Widget { return kit.NewScrollbar(kit.ScrollbarOpts{}) },
			func() kit.Widget { return kit.NewScrollbar(kit.ScrollbarOpts{}, kit.ScrollbarOpts{}) },
		},
		{
			"Canvas",
			func() kit.Widget { return kit.NewCanvas() },
			func() kit.Widget { return kit.NewCanvas(kit.Opts{}) },
			func() kit.Widget { return kit.NewCanvas(kit.Opts{}, kit.Opts{}) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := kit.BaseOf(tt.omitted()), kit.BaseOf(tt.zero())
			require.Equal(t, a.Meta, b.Meta)
			require.Equal(t, a.Visible(), b.Visible())
			require.Equal(t, a.Enabled(), b.Enabled())

			for _, name := range []string{"Text", "Label", "Placeholder", "Value", "Defval", "Vmin", "Vmax", "Step", "Precision", "Factor", "Color"} {
				left := reflect.ValueOf(a.Widget).Elem().FieldByName(name)
				if left.IsValid() && left.Kind() != reflect.Struct {
					require.Equal(
						t,
						left.Interface(),
						reflect.ValueOf(b.Widget).Elem().FieldByName(name).Interface(),
						name,
					)
				}
			}
			require.Panics(t, func() { tt.multiple() })
		})
	}
}

func TestLeafOptionsValues(t *testing.T) {
	n := number.NewNumberField("n", 5, number.NumberOpts{Default: new(0.0), Step: new(0.0)})
	require.Equal(t, 5.0, n.Value)
	require.Zero(t, n.Defval)
	require.Zero(t, n.Step)
	require.Zero(t, kit.NewSeparator(kit.SeparatorOpts{Factor: new(0.0)}).Factor)
	require.Zero(t, controls.NewCheckbox("x", true, controls.CheckOpts{Default: new(false)}).Defval)
	require.Equal(t, kit.Color{}, kit.Color(colorpicker.NewColorSwatch("x", kit.Color{}).Color))
	require.Equal(t, 1.0, number.NewNum("x", 2).Step)
	require.Equal(t, 0.1, number.NewNum("x", 2.0).Step)
	var got float64
	n = number.NewNumberField("n", 5, number.NumberOpts{OnChange: func(v float64) { got = v }})
	n.Value = 7
	kit.Callbacks(n).Change(n.BaseWidget())
	require.Equal(t, 7.0, got)
	clicked := false
	b := controls.NewButton("ok", controls.ButtonOpts{OnClick: func() { clicked = true }})
	kit.Callbacks(b).Click()
	require.True(t, clicked)
}
