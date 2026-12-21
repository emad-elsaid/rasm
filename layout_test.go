// Tests for the layout passes and the first classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestContext_DamageMoved(t *testing.T) {
	r := gpu.NewRaster(400, 300)
	root := newTestStack()
	ctx := NewContext(root)

	testFrame(r)
	testRD.ClipReset(400, 300)

	root.X, root.Y, root.W, root.H = 0, 0, 400, 300

	reach := ctx.damageMoved(&root.Base, true, false)
	require.GreaterOrEqual(t, reach, 0)
	require.Equal(t, R(0, 0, 400, 300), root.Shown)

	// a move damages old and new; a fresh context is full-dirty, so the
	// frame loop clears that flag first (as drawing does)
	ctx.FullDirty = false
	ctx.Dirty = nil
	ctx.damageGrown(root.Shown, 3)
	require.Len(t, ctx.Dirty, 1)
}

type layoutRendererProbe struct {
	Base
	measured, arranged *Renderer
}

func newLayoutRendererProbe() *layoutRendererProbe {
	w := &layoutRendererProbe{}
	InitBase(w)

	return w
}

func (*layoutRendererProbe) WidgetInfo() Metadata {
	return Metadata{Name: "layout renderer probe"}
}

func (w *layoutRendererProbe) Measure(rd *Renderer) (int, int) {
	w.measured = rd

	return 20, 10
}

func (w *layoutRendererProbe) Arrange(rd *Renderer) {
	w.arranged = rd
}

func TestContext_Layout(t *testing.T) {
	for _, render := range []bool{false, true} {
		t.Run(map[bool]string{false: "standalone", true: "render"}[render], func(t *testing.T) {
			probe := newLayoutRendererProbe()
			ctx := NewContext(probe)
			t.Cleanup(ctx.Free)

			ctx.WinW, ctx.WinH = 100, 50

			if render {
				r := gpu.NewRaster(100, 50)
				_, drawErr := ctx.Render(r, 100, 50, true)
				require.NoError(t, drawErr)
				require.NotSame(t, ctx.RD, probe.measured)
				require.Same(t, probe.measured, probe.arranged)
			} else {
				ctx.Layout()
				require.Same(t, ctx.RD, probe.measured)
				require.Same(t, probe.measured, probe.arranged)
			}
		})
	}
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
