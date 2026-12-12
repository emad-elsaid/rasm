// An external package adds a widget with typed constructors alone.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

// dot fills its rect red; it lives outside kit and uses only exported APIs.
var dotClass = &kit.Class{
	Name:    "plugin-dot",
	Measure: func(rd *kit.Renderer, n *kit.Node) (int, int) { return 40, 24 },
	Draw: func(rd *kit.Renderer, n *kit.Node) {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), kit.RGBA([4]uint8{255, 0, 0, 255}))
	},
}

func newDot() *kit.Node { return kit.NewNode(dotClass) }

func TestExternalPluginWidget(t *testing.T) {
	n := newDot()
	require.NotNil(t, n)
	require.Equal(t, "plugin-dot", n.Type())

	root := kit.NewColumn()
	root.Add(n)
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
