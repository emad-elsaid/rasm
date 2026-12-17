// SPDX-License-Identifier: GPL-3.0-or-later

// Package menutest supports headless menu and choice tests.
package menutest

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
)

// MenuRig creates a context sized for popup placement tests.
func MenuRig(t *testing.T) (*kit.Context, *kit.Base) {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

// DrawRig begins a clipped frame on a fresh raster.
func DrawRig(testRD *kit.Renderer, w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

// PickerRig creates a context sized for choice controls.
func PickerRig(t *testing.T) (*kit.Context, *kit.Base) {
	t.Helper()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

// Pixel reads a packed raster pixel.
func Pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// A11yByName finds an accessible node by its label.
func A11yByName(t *testing.T, nodes []kit.A11yNode, name string) kit.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	t.Fatalf("no accessibility node named %q", name)

	return kit.A11yNode{}
}
