// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/stretchr/testify/require"
)

func TestColorPicker(t *testing.T) {
	root := kit.NewColumn()
	ctx := coretest.Bind(root)
	cp := colorpicker.NewColorSwatch("Color", kit.Color{0.2, 0.4, 0.6, 1}, colorpicker.SwatchOpts{})
	root.Add(cp)
	require.Equal(t, "swatch", cp.Type())
	ctx.Configure(300, 200)
	ctx.Press(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	ctx.Release(cp.X+cp.W/2, cp.Y+cp.H/2, 0)
	require.Equal(t, 1, ctx.PopupCount())
	picker := kit.As[*colorpicker.ColorPicker](ctx.Popup(0))
	require.NotNil(t, picker)
	require.NotNil(t, picker.Circle)
	require.NotNil(t, picker.ValueStrip)
	require.NotNil(t, picker.Tabs)

	for _, slider := range picker.Sliders {
		require.NotNil(t, slider)
	}
	require.NotNil(t, picker.AlphaSlider)
	require.NotNil(t, picker.Hex)
	require.NotNil(t, picker.Dropper)
}
