// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/stretchr/testify/require"
)

func TestLeafOptionsArity(t *testing.T) {
	tests := []struct {
		name                    string
		omitted, zero, multiple func() *kit.Node
	}{
		{
			"Label",
			func() *kit.Node { return Label("hi") },
			func() *kit.Node { return Label("hi", LabelOpts{}) },
			func() *kit.Node { return Label("hi", LabelOpts{}, LabelOpts{}) },
		},
		{
			"Separator",
			func() *kit.Node { return Separator() },
			func() *kit.Node { return Separator(SeparatorOpts{}) },
			func() *kit.Node { return Separator(SeparatorOpts{}, SeparatorOpts{}) },
		},
		{
			"Spacer",
			func() *kit.Node { return Spacer() },
			func() *kit.Node { return Spacer(core.Opts{}) },
			func() *kit.Node { return Spacer(core.Opts{}, core.Opts{}) },
		},
		{
			"Progress",
			func() *kit.Node { return Progress(0.4) },
			func() *kit.Node { return Progress(0.4, ProgressOpts{}) },
			func() *kit.Node { return Progress(0.4, ProgressOpts{}, ProgressOpts{}) },
		},
		{
			"Button",
			func() *kit.Node { return Button("hi") },
			func() *kit.Node { return Button("hi", ButtonOpts{}) },
			func() *kit.Node { return Button("hi", ButtonOpts{}, ButtonOpts{}) },
		},
		{
			"IconButton",
			func() *kit.Node { return IconButton("") },
			func() *kit.Node { return IconButton("", IconButtonOpts{}) },
			func() *kit.Node { return IconButton("", IconButtonOpts{}, IconButtonOpts{}) },
		},
		{
			"Checkbox",
			func() *kit.Node { return Checkbox("x", true) },
			func() *kit.Node { return Checkbox("x", true, CheckOpts{}) },
			func() *kit.Node { return Checkbox("x", true, CheckOpts{}, CheckOpts{}) },
		},
		{
			"Toggle",
			func() *kit.Node { return Toggle("x", true) },
			func() *kit.Node { return Toggle("x", true, CheckOpts{}) },
			func() *kit.Node { return Toggle("x", true, CheckOpts{}, CheckOpts{}) },
		},
		{
			"Decorator",
			func() *kit.Node { return Decorator(true) },
			func() *kit.Node { return Decorator(true, CheckOpts{}) },
			func() *kit.Node { return Decorator(true, CheckOpts{}, CheckOpts{}) },
		},
		{
			"NumberField",
			func() *kit.Node { return NumberField("x", 2) },
			func() *kit.Node { return NumberField("x", 2, NumberOpts{}) },
			func() *kit.Node { return NumberField("x", 2, NumberOpts{}, NumberOpts{}) },
		},
		{
			"Int",
			func() *kit.Node { return Int("x", 2) },
			func() *kit.Node { return Int("x", 2, NumberOpts{}) },
			func() *kit.Node { return Int("x", 2, NumberOpts{}, NumberOpts{}) },
		},
		{
			"Num",
			func() *kit.Node { return Num("x", 2) },
			func() *kit.Node { return Num("x", 2, NumberOpts{}) },
			func() *kit.Node { return Num("x", 2, NumberOpts{}, NumberOpts{}) },
		},
		{
			"NumberSlider",
			func() *kit.Node { return NumberSlider("x", 0.4) },
			func() *kit.Node { return NumberSlider("x", 0.4, NumberOpts{}) },
			func() *kit.Node { return NumberSlider("x", 0.4, NumberOpts{}, NumberOpts{}) },
		},
		{
			"TextField",
			func() *kit.Node { return TextField("x", "value") },
			func() *kit.Node { return TextField("x", "value", TextOpts{}) },
			func() *kit.Node { return TextField("x", "value", TextOpts{}, TextOpts{}) },
		},
		{
			"SearchField",
			func() *kit.Node { return SearchField("value") },
			func() *kit.Node { return SearchField("value", TextOpts{}) },
			func() *kit.Node { return SearchField("value", TextOpts{}, TextOpts{}) },
		},
		{
			"HotkeyField",
			func() *kit.Node { return HotkeyField("x", "value") },
			func() *kit.Node { return HotkeyField("x", "value", TextOpts{}) },
			func() *kit.Node { return HotkeyField("x", "value", TextOpts{}, TextOpts{}) },
		},
		{
			"TextArea",
			func() *kit.Node { return TextArea("value") },
			func() *kit.Node { return TextArea("value", TextAreaOpts{}) },
			func() *kit.Node { return TextArea("value", TextAreaOpts{}, TextAreaOpts{}) },
		},
		{
			"Dropdown",
			func() *kit.Node { return Dropdown("x", []string{"a", "b"}, "b") },
			func() *kit.Node { return Dropdown("x", []string{"a", "b"}, "b", DropdownOpts{}) },
			func() *kit.Node { return Dropdown("x", []string{"a", "b"}, "b", DropdownOpts{}, DropdownOpts{}) },
		},
		{
			"EnumRow",
			func() *kit.Node { return EnumRow("x", []string{"a", "b"}, "b") },
			func() *kit.Node { return EnumRow("x", []string{"a", "b"}, "b", EnumOpts{}) },
			func() *kit.Node { return EnumRow("x", []string{"a", "b"}, "b", EnumOpts{}, EnumOpts{}) },
		},
		{
			"ColorSwatch",
			func() *kit.Node { return ColorSwatch("x", core.Color{}) },
			func() *kit.Node { return ColorSwatch("x", core.Color{}, SwatchOpts{}) },
			func() *kit.Node { return ColorSwatch("x", core.Color{}, SwatchOpts{}, SwatchOpts{}) },
		},
		{
			"Meter",
			func() *kit.Node { return Meter(0.4) },
			func() *kit.Node { return Meter(0.4, MeterOpts{}) },
			func() *kit.Node { return Meter(0.4, MeterOpts{}, MeterOpts{}) },
		},
		{
			"Scrollbar",
			func() *kit.Node { return Scrollbar() },
			func() *kit.Node { return Scrollbar(ScrollbarOpts{}) },
			func() *kit.Node { return Scrollbar(ScrollbarOpts{}, ScrollbarOpts{}) },
		},
		{
			"Canvas",
			func() *kit.Node { return Canvas() },
			func() *kit.Node { return Canvas(core.Opts{}) },
			func() *kit.Node { return Canvas(core.Opts{}, core.Opts{}) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := tt.omitted(), tt.zero()
			require.Equal(t, a.Meta, b.Meta)
			require.Equal(
				t,
				[]any{
					a.Text,
					a.Label,
					a.Placeholder,
					a.Value,
					a.Defval,
					a.Vmin,
					a.Vmax,
					a.Step,
					a.Factor,
					a.Precision,
					a.Flags,
					a.Color,
				},
				[]any{
					b.Text,
					b.Label,
					b.Placeholder,
					b.Value,
					b.Defval,
					b.Vmin,
					b.Vmax,
					b.Step,
					b.Factor,
					b.Precision,
					b.Flags,
					b.Color,
				},
			)
			require.Panics(t, func() { tt.multiple() })
		})
	}
}

func TestLeafOptionsValues(t *testing.T) {
	n := NumberField("n", 5, NumberOpts{Default: new(0.0), Step: new(0.0)})
	require.Equal(t, 5.0, n.Value)
	require.Zero(t, n.Defval)
	require.Zero(t, n.Step)
	require.Zero(t, Separator(SeparatorOpts{Factor: new(0.0)}).Factor)
	require.Zero(t, Checkbox("x", true, CheckOpts{Default: new(false)}).Defval)
	require.Equal(t, core.Color{}, core.Color(ColorSwatch("x", core.Color{}).Color))
	require.Equal(t, 1.0, Num("x", 2).Step)
	require.Equal(t, 0.1, Num("x", 2.0).Step)
	var got float64
	n = NumberField("n", 5, NumberOpts{OnChange: func(v float64) { got = v }})
	n.Value = 7
	core.Callbacks(n).Change(n)
	require.Equal(t, 7.0, got)
	clicked := false
	b := Button("ok", ButtonOpts{OnClick: func() { clicked = true }})
	core.Callbacks(b).Click()
	require.True(t, clicked)
}
