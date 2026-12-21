// SPDX-License-Identifier: GPL-3.0-or-later

// Package menutest supports headless menu and choice tests.
package menutest

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
)

// MenuRig creates a context sized for popup placement tests.
func MenuRig(t *testing.T) (*rasm.Context, *rasm.Base) {
	t.Helper()
	rasm.SetScale(1)
	rasm.MeasureReset()

	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

// DrawRig begins a clipped frame on a fresh raster.
func DrawRig(testRD *rasm.Renderer, w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

// PickerRig creates a context sized for choice controls.
func PickerRig(t *testing.T) (*rasm.Context, *rasm.Base) {
	t.Helper()

	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

// Pixel reads a packed raster pixel.
func Pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// A11yByName finds an accessible node by its label.
func A11yByName(t *testing.T, nodes []rasm.A11yNode, name string) rasm.A11yNode {
	t.Helper()

	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}

	t.Fatalf("no accessibility node named %q", name)

	return rasm.A11yNode{}
}
