// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the layout passes and the first classes.

package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

type layoutRendererProbe struct {
	Base
	Container

	measured, arranged   *Renderer
	onMeasure, onArrange func(*Renderer)
	reflows              int
}

func TestContext_DamageMoved(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)

	root.geometry().X, root.geometry().Y, root.geometry().W, root.geometry().H = 0, 0, 400, 300

	reach := ctx.damageMoved(&root.Base, true, false, NodeRect(root), NodeRect(root))
	require.GreaterOrEqual(t, reach, 0)
	require.Equal(t, Pixels(0, 0, 400, 300), root.geometry().shown)

	// a move damages old and new; a fresh context is full-dirty, so the
	// frame loop clears that flag first (as drawing does)
	ctx.FullDirty = false
	ctx.Dirty = nil
	ctx.damageGrown(root.geometry().shown, 3)
	require.Len(t, ctx.Dirty, 1)
}

func TestLayoutResult_At(t *testing.T) {
	t.Run("a retained result restores all child positions", func(t *testing.T) {
		root, child := newLayoutRendererProbe(), newLayoutRendererProbe()
		root.Add(child)

		rd := NewRenderer()
		offset := float32(4)

		root.onMeasure = func(rd *Renderer) {
			rd.Place(Layout(child, rd, Tight(0, 0)), offset, 6)
		}

		first := Layout(root, rd, Tight(40, 30))

		offset = 12

		second := Layout(root, rd, Tight(60, 30))

		require.Empty(t, child.Box().LayoutRect)

		second.At(rd, 1, 2)
		require.Equal(t, R(13, 8, 0, 0), child.Box().LayoutRect)
		first.At(rd, 1, 2)
		require.Equal(t, R(5, 8, 0, 0), child.Box().LayoutRect)
		Layout(child, rd, Tight(10, 10)).At(rd, 40, 50)
		first.At(rd, 1, 2)
		require.Equal(t, R(5, 8, 0, 0), child.Box().LayoutRect)
	})

	t.Run("moving a subtree only publishes its relative positions", func(t *testing.T) {
		root, child := newLayoutRendererProbe(), newLayoutRendererProbe()
		root.Add(child)

		rd := NewRenderer()
		visits := 0

		root.onMeasure = func(rd *Renderer) {
			visits++

			rd.Place(Layout(child, rd, Constraints{MinWidth: 30, MaxWidth: 40, MaxHeight: 8}), 2.25, 4)
		}

		Layout(root, rd, Tight(50, 25)).At(rd, 10, 20)
		require.Equal(t, R(12.25, 24, 30, 8), child.Box().LayoutRect)
		Layout(root, rd, Tight(50, 25)).At(rd, 50, 80)
		require.Equal(t, 1, visits)
		require.Equal(t, R(52.25, 84, 30, 8), child.Box().LayoutRect)
		require.Equal(t, Pixels(52, 84, 30, 8), NodeRect(child))

		child.Relayout()
		Layout(root, rd, Tight(50, 25)).At(rd, 50, 80)
		require.Equal(t, 2, visits)
	})

	probe := newLayoutRendererProbe()
	rd := NewRenderer()

	rd.ViewScale = 1.25
	probe.SetGeometry(Geom{Reqw: 13 * rd.Scale(), Reqh: 7.75})

	w, h := Layout(probe, rd, Loose(0)).Preferred()
	require.InDelta(t, 16.25, w, 0)
	require.InDelta(t, 7.75, h, 0)

	right := 0

	for i := range 10 {
		Layout(probe, rd, Tight(w, h)).At(rd, float32(i)*w, 0)
		require.Equal(t, right, probe.Box().X)
		require.InDelta(t, w, probe.Box().LayoutRect.W(), 0)

		right = probe.Box().X + probe.Box().W
	}

	require.Equal(t, 163, right)

	probe.arranged = nil
	Layout(probe, rd, Tight(w, h)).At(rd, 146.375, 0)
	require.Same(t, rd, probe.arranged)
	require.InDelta(t, 146.375, probe.Box().LayoutRect.Xmin, 0)
}

func TestContext_Layout(t *testing.T) {
	for name, scale := range map[string]float32{"layout": 1, "scaled probe": 2} {
		t.Run("header measurement remounts both trees during "+name, func(t *testing.T) {
			root, header := newLayoutRendererProbe(), newLayoutRendererProbe()
			header.SetFontScale(scale)

			ctx := NewContext(root)
			ctx.SetHeader(header)

			header.onMeasure = func(*Renderer) {
				header.onMeasure = nil

				ctx.Free()

				next := NewContext(root)
				t.Cleanup(next.Free)
				next.SetHeader(header)
				next.Configure(200, 80)
			}

			_, err := ctx.Render(gpu.NewRaster(100, 50), 100, 50, true)
			require.NoError(t, err)
			require.True(t, ctx.closed)
			require.Same(t, root.Ctx().RD, root.measured)
			require.Same(t, header.Ctx().measureEpoch, header.geometry().layoutGen)
			require.Zero(t, ctx.HeaderHeight())
		})
	}

	t.Run("arrangement remounts before next child", func(t *testing.T) {
		root, child := newLayoutRendererProbe(), newLayoutRendererProbe()
		root.Add(child)

		ctx := NewContext(root)

		root.onArrange = func(rd *Renderer) {
			width := root.Box().LayoutRect.W()

			if rd.Ctx == ctx {
				ctx.Free()

				next := NewContext(root)
				t.Cleanup(next.Free)
				next.Configure(200, 80)
			}

			Layout(child, rd, Tight(width, 20)).At(rd, 0, 0)
		}

		ctx.Configure(100, 50)
		require.True(t, ctx.closed)
		require.Equal(t, 200, child.Box().W)
		require.Same(t, child.Ctx().RD, child.arranged)
	})

	t.Run("unfinished reflow resumes on the next layout", func(t *testing.T) {
		probe := newLayoutRendererProbe()
		ctx := NewContext(probe)

		defer ctx.Free()

		probe.reflows = 5

		ctx.Configure(100, 50)
		require.True(t, ctx.LayoutDirty)
		require.False(t, ctx.Reflowing())

		ctx.Layout()
		require.Zero(t, probe.reflows)
		require.False(t, ctx.LayoutDirty)
	})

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

func newLayoutRendererProbe() *layoutRendererProbe {
	w := &layoutRendererProbe{}
	InitBase(w, w.Component())

	return w
}

func (*layoutRendererProbe) Metadata() Metadata {
	return Metadata{Name: "layout renderer probe"}
}

func (w *layoutRendererProbe) Layout(rd *Renderer, _ Constraints) (width, height float32) {
	w.measured = rd
	if w.onMeasure != nil {
		w.onMeasure(rd)
	}

	return 20, 10
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func (w *layoutRendererProbe) Placed(rd *Renderer) {
	w.arranged = rd
	if w.onArrange != nil {
		w.onArrange(rd)
	}

	if w.reflows > 0 {
		w.reflows--
		w.Reflow()
	}
}
