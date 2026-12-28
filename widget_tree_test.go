// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"

	"github.com/emad-elsaid/rasm/widgets/text"

	"github.com/stretchr/testify/require"
)

type scaleTree struct {
	rasm.Base
	rasm.Container
	before, after float32
}

func (w *scaleTree) DrawTree(rd *rasm.Renderer) {
	w.before = rd.TextScale
	rasm.DrawKids(w, rd)

	w.after = rd.TextScale
}

func TestDrawTreeIn(t *testing.T) {
	parent, child := &scaleTree{}, &scaleTree{}
	rasm.InitBase(parent, parent.Component())
	rasm.InitBase(child)
	parent.Add(child)

	parent.FontScale = 2

	rd := rasm.NewRenderer()
	rd.BeginFrame(gpu.NewRaster(80, 48), 80, 48)

	rd.TextScale = 3
	rasm.DrawTree(parent, rd)
	require.InDelta(t, 2, parent.before, 0)
	require.InDelta(t, 1, child.before, 0)
	require.InDelta(t, 2, parent.after, 0)
	require.InDelta(t, 3, rd.TextScale, 0)
}

func renderRig(t *testing.T) (*rasm.Context, *gpu.Raster, *rasm.Base) {
	t.Helper()

	r := gpu.NewRaster(200, 100)
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	root.Add(text.New("Hello render", text.Opt{}))

	return ctx, r, &root.Base
}

func TestContext_Configure(t *testing.T) {
	ctx, r, root := renderRig(t)
	require.True(t, ctx.Configure(200, 100))
	require.False(t, ctx.Configure(200, 100))
	require.Equal(t, 200, ctx.WinW)
	require.Equal(t, 100, ctx.WinH)
	require.True(t, ctx.Configure(240, 120))
	require.Equal(t, 240, ctx.WinW)
	require.True(t, root.W >= 240 || ctx.LayoutDirty)

	_ = r
}
