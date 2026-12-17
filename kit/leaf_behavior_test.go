// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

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
