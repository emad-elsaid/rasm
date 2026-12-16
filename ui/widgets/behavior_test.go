// SPDX-License-Identifier: GPL-3.0-or-later

package widgets_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/core/coretest"
	. "github.com/emad-elsaid/bui-go/ui/widgets"
	"github.com/stretchr/testify/require"
)

func TestLabelAndTextMapping(t *testing.T) {
	col := core.Color{1, 0.5, 0.25, 1}
	n := Label("Hi", LabelOpts{
		Opts:  core.Opts{Desc: "d"},
		Icon:  "CHECKMARK",
		Align: core.AlignCenter,
		Color: &col,
		Bold:  true,
	})
	require.Equal(t, "label", n.Type())
	require.Equal(t, "Hi", n.Text)
	require.Equal(t, kit.IconsLookup("CHECKMARK"), n.Icon)
	require.Equal(t, kit.AlignCenter, n.Align)
	require.True(t, n.HasColorText)
	require.Equal(t, [4]uint8{255, 128, 64, 255}, n.ColorText)
	require.NotZero(t, n.Flags&kit.NFBold)
	require.Equal(t, "d", n.Desc)
	require.Zero(t, Label("x", LabelOpts{}).Align)

	tf := TextField("Name", "Cube", TextOpts{
		Placeholder: "type", Icon: "FILE", Live: true,
	})
	require.Equal(t, "text", tf.Type())
	require.Equal(t, "Name", tf.Label)
	require.Equal(t, "Cube", tf.Text)
	require.Equal(t, "type", tf.Placeholder)
	require.Equal(t, kit.IconsLookup("FILE"), tf.Icon)
	require.NotZero(t, tf.Flags&kit.NFLive)

	sf := SearchField("", TextOpts{})
	require.Equal(t, "search", sf.Type())
	require.Empty(t, sf.Placeholder)

	ta := TextArea("one\ntwo", TextAreaOpts{Rows: 4})
	require.Equal(t, "textarea", ta.Type())
	require.Equal(t, 4, ta.Rows)
	text := ta.TextValue()
	require.Equal(t, "one\ntwo", text)

	hk := HotkeyField("Key", "Ctrl K", TextOpts{})
	require.Equal(t, "hotkey", hk.Type())
	require.Equal(t, "Ctrl K", hk.Text)
}

func TestSwatchAndMeter(t *testing.T) {
	var got core.Color
	sw := ColorSwatch("Color", core.Color{2, -1, 0.5, 2}, SwatchOpts{
		Picker: "square", NoAlpha: true,
		OnChange: func(c core.Color) { got = c },
	})
	require.Equal(t, "swatch", sw.Type())
	require.Equal(t, "Color", sw.Label)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)
	require.InDelta(t, 0.5, sw.Color[2], 1e-6)
	require.InDelta(t, 1, sw.Color[3], 1e-6)
	require.NotZero(t, sw.Flags&kit.NFSquare)
	require.Zero(t, sw.Flags&kit.NFAlpha)

	root := kit.NewColumn().BaseWidget()
	root.Add(sw)
	_ = coretest.Bind(root)
	sw.SetValueColor([4]float32{0.1, 0.2, 0.3, 1})
	require.InDelta(t, 0.1, got[0], 1e-6)
	require.InDelta(t, 0.2, got[1], 1e-6)
	require.InDelta(t, 0.3, got[2], 1e-6)
	require.InDelta(t, 1, got[3], 1e-6)

	m := Meter(3, MeterOpts{
		Min: new(-10.0), Max: new(10.0),
		Low: new(-2.0), High: new(4.0), Optimum: new(0.0),
	})
	require.Equal(t, "meter", m.Type())
	require.InDelta(t, -10, m.Vmin, 1e-9)
	require.InDelta(t, 10, m.Vmax, 1e-9)
	require.InDelta(t, 3, m.Value, 1e-9)
	for key, want := range map[string]float64{"low": -2, "high": 4, "optimum": 0} {
		gotV, ok := m.Widget.(kit.NumGetter).GetNum(key)
		require.True(t, ok)
		require.InDelta(t, want, gotV, 1e-9)
	}
}
