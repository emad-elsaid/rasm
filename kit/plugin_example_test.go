// An external package adds a widget with typed constructors alone.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type dot struct{ kit.Base }

func (*dot) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "plugin-dot"}
}

func (*dot) Measure(*kit.Renderer) (int, int) {
	return 40, 24
}

func (d *dot) Draw(rd *kit.Renderer) {
	rd.FillF(float32(d.X), float32(d.Y), float32(d.W), float32(d.H), kit.RGBA([4]uint8{255, 0, 0, 255}))
}

func newDot() *dot {
	d := &dot{}
	kit.InitBase(d)

	return d
}

func TestExternalPluginWidget(t *testing.T) {
	n := newDot()
	require.NotNil(t, n)
	require.Equal(t, "plugin-dot", n.Type())
	require.Same(t, n, n.Widget)
	require.Nil(t, n.Parent)
	require.Equal(t, float32(1), n.Weight)

	root := column.New(column.Opt{})
	require.True(t, root.Add(n))
	ctx := kit.NewContext(root)
	defer ctx.Free()

	r := gpu.NewRaster(120, 80)
	ctx.Render(r, 120, 80, true)

	require.Positive(t, n.W)
	require.Positive(t, n.H)
	x, y := n.X+n.W/2, n.Y+n.H/2
	require.Less(t, y*r.Width()+x, len(r.Pixels()))
	pix := r.Pixels()[y*r.Width()+x]
	require.Equal(t, uint32(0x00FF0000), pix, "the plugin's Draw reached the raster")
}
