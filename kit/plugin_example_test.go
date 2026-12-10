// An external package adds a widget through the registry alone.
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
type dot struct{}

func (dot) ClassName() string { return "plugin-dot" }

func (dot) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return 40, 24 }

func (dot) Draw(rd *kit.Renderer, n *kit.Node) {
	rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), kit.RGBA([4]uint8{255, 0, 0, 255}))
}

func TestExternalPluginWidget(t *testing.T) {
	reg := kit.NewRegistry()
	reg.Register(kit.NewClass(dot{}, kit.ClassMeta{Name: "plugin-dot"}))

	require.Nil(t, kit.ClassFind("plugin-dot"), "local registry stays isolated")
	require.Nil(t, kit.NewNode("plugin-dot"))

	n := reg.NewNode("plugin-dot")
	require.NotNil(t, n)
	require.Equal(t, "plugin-dot", n.Type())

	root := kit.NewNode("column")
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
