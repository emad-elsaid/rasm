// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestLeafDefaults(t *testing.T) {
	for name, w := range map[string]kit.Widget{
		"label":     label.New("hi", label.Opt{}),
		"progress":  progress.New(0.4, progress.Opt{}),
		"button":    button.New("hi", button.Opt{}),
		"checkbox":  checkbox.New("x", true, checkbox.Opt{}),
		"toggle":    toggle.New("x", true, toggle.Opt{}),
		"decorator": decorator.New(true, decorator.Opt{}),
		"number":    number.New("x", 2, number.Opt{}),
		"slider":    slider.New("x", 0.4, slider.Opt{}),
		"text":      text.New("x", "value", text.Opt{}),
		"search":    search.New("value", search.Opt{}),
		"hotkey":    hotkey.New("x", "value", hotkey.Opt{}),
		"textarea":  textarea.New("value", textarea.Opt{}),
		"dropdown":  dropdown.New("x", []string{"a", "b"}, "b", dropdown.Opt{}),
		"enum":      enum.New("x", []string{"a", "b"}, "b", enum.Opt{}),
		"swatch":    swatch.New("x", kit.Color{}, swatch.Opt{}),
		"meter":     meter.New(0.4, meter.Opt{}),
		"separator": separator.New(separator.Opt{}),
		"scrollbar": scrollbar.New(scrollbar.Opt{}),
		"canvas":    canvas.New(canvas.Opt{}),
	} {
		t.Run(name, func(t *testing.T) {
			n := kit.BaseOf(w)
			require.True(t, n.Visible())
			require.True(t, n.Enabled())
		})
	}
}

func TestLeafOptionsValues(t *testing.T) {
	n := number.New("n", 5, number.Opt{Default: new(0.0), Step: new(0.0)})
	require.Equal(t, 5.0, n.Value)
	require.Zero(t, n.Defval)
	require.Zero(t, n.Step)
	require.Zero(t, separator.New(separator.Opt{Factor: new(0.0)}).Factor)
	require.Zero(t, checkbox.New("x", true, checkbox.Opt{Default: new(false)}).Defval)
	require.Equal(t, kit.Color{}, kit.Color(swatch.New("x", kit.Color{}, swatch.Opt{}).Color))
	require.Equal(t, 1.0, number.New("x", 2, number.Opt{Integer: true}).Step)
	require.Equal(t, 0.1, number.New("x", 2, number.Opt{}).Step)
	var got float64
	n = number.New("n", 5, number.Opt{OnChange: func(v float64) { got = v }})
	n.Value = 7
	kit.Callbacks(n).Change(n.BaseWidget())
	require.Equal(t, 7.0, got)
	clicked := false
	b := button.New("ok", button.Opt{OnClick: func() { clicked = true }})
	kit.Callbacks(b).Click()
	require.True(t, clicked)
}

func TestLabelAndTextMapping(t *testing.T) {
	col := kit.Color{1, 0.5, 0.25, 1}
	n := label.New("Hi", label.Opt{
		Desc:  "d",
		Icon:  "CHECKMARK",
		Align: kit.AlignCenter,
		Color: &col,
		Bold:  true,
	})
	require.Equal(t, "label", n.Type())
	require.Equal(t, "Hi", n.Text)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), n.Icon)
	require.Equal(t, kit.AlignCenter, n.Align)
	require.True(t, n.HasColorText)
	require.Equal(t, [4]uint8{255, 128, 64, 255}, n.ColorText)
	require.NotZero(t, n.Bold)
	require.Equal(t, "d", n.Desc)
	require.Zero(t, label.New("x", label.Opt{}).Align)

	tf := text.New("Name", "Cube", text.Opt{
		Placeholder: "type", Icon: "FILE", Live: true,
	})
	require.Equal(t, "text", tf.Type())
	require.Equal(t, "Name", tf.Label)
	require.Equal(t, "Cube", tf.Text)
	require.Equal(t, "type", tf.Placeholder)
	require.Equal(t, kit.IconsLookup("FILE"), tf.Icon)
	require.NotZero(t, tf.Live)

	sf := search.New("", search.Opt{})
	require.Equal(t, "search", sf.Type())
	require.Empty(t, sf.Placeholder)

	ta := textarea.New("one\ntwo", textarea.Opt{Rows: 4})
	require.Equal(t, "textarea", ta.Type())
	require.Equal(t, 4, ta.Rows)
	value := ta.TextValue()
	require.Equal(t, "one\ntwo", value)

	hk := hotkey.New("Key", "Ctrl K", hotkey.Opt{})
	require.Equal(t, "hotkey", hk.Type())
	require.Equal(t, "Ctrl K", hk.Text)
}

func TestSwatchAndMeter(t *testing.T) {
	var got kit.Color
	sw := swatch.New("Color", kit.Color{2, -1, 0.5, 2}, swatch.Opt{
		Picker: "square", NoAlpha: true,
		OnChange: func(c kit.Color) { got = c },
	})
	require.Equal(t, "swatch", sw.Type())
	require.Equal(t, "Color", sw.Label)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)
	require.InDelta(t, 0.5, sw.Color[2], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
	require.NotZero(t, sw.Square)
	require.Zero(t, sw.Alpha)

	root := column.New(column.Opt{}).BaseWidget()
	root.Add(sw)
	_ = coretest.Bind(root)
	sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)

	m := meter.New(3, meter.Opt{
		Min: new(-10.0), Max: new(10.0),
		Low: new(-2.0), High: new(4.0), Optimum: new(0.0),
	})
	require.Equal(t, "meter", m.Type())
	require.InDelta(t, -10, m.Vmin, 1e-9)
	require.InDelta(t, 10, m.Vmax, 1e-9)
	require.InDelta(t, 3, m.Value, 1e-9)

	require.InDelta(t, -2, m.Low(), 1e-9)
	require.InDelta(t, 4, m.High(), 1e-9)
	require.InDelta(t, 0, m.Optimum(), 1e-9)
}
