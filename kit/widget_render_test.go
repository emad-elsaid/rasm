// Tests for the frame loop, the region scrollbar and the animations.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/stretchr/testify/require"
)

func renderRig(t *testing.T) (*kit.Context, *gpu.Raster, *kit.Base) {
	t.Helper()
	r := gpu.NewRaster(200, 100)
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	root.Add(label.New("Hello render", label.Opt{}))

	return ctx, r, root
}

func TestRenderFullAndClean(t *testing.T) {
	ctx, r, _ := renderRig(t)
	require.True(t, ctx.NeedsRender() || ctx.LayoutDirty)
	require.Equal(t, 1, ctx.Render(r, 200, 100, true))
	lit := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 0)
	require.False(t, ctx.NeedsRender())
	require.Equal(t, 0, ctx.Render(r, 200, 100, false))
}

func TestRenderCommandsReplayMatchesCPU(t *testing.T) {
	const width, height = 160, 64
	directRaster := gpu.NewRaster(width, height)
	recordingRaster := gpu.NewRaster(width, height)
	replayRaster := gpu.NewRaster(width, height)

	directRoot := column.New(column.Opt{}).BaseWidget()
	directRoot.Add(label.New("Command replay", label.Opt{}))
	directContext := kit.NewContext(directRoot)
	directContext.Render(directRaster, width, height, true)

	recordingRoot := column.New(column.Opt{}).BaseWidget()
	recordingRoot.Add(label.New("Command replay", label.Opt{}))
	recordingContext := kit.NewContext(recordingRoot)
	commands := gpu.NewCommandBuffer()
	recordingRaster.AttachSink(commands)
	recordingContext.Render(recordingRaster, width, height, true)
	recordingRaster.DetachSink()

	backend := gpu.NewSoftwareBackend(replayRaster)
	require.NoError(t, commands.Replay(backend))
	require.Equal(t, directRaster.Pixels(), replayRaster.Pixels())
}

func TestRenderDamageRegions(t *testing.T) {
	ctx, r, root := renderRig(t)
	ctx.Render(r, 200, 100, true)
	before := append([]uint32(nil), r.Pixels()...)
	kit.As[*label.Label](root.Child(0)).SetText("changed") // the label property change damages it
	regions := ctx.Render(r, 200, 100, false)
	require.Equal(t, 1, regions)
	require.False(t, ctx.NeedsRender())
	changed := 0

	for i := range before {
		if before[i] != r.Pixels()[i] {
			changed++
		}
	}
	require.Greater(t, changed, 0, "the label's pixels were repainted")
}

func TestConfigure(t *testing.T) {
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

func TestIsHorizontalStack(t *testing.T) {
	cases := []struct {
		name   string
		widget kit.Widget
		want   bool
	}{
		{"row", row.New(row.Opt{}), true},
		{"split", split.New(nil, nil, split.Opt{}), true},
		{"column", column.New(column.Opt{}), false},
		{"grid", grid.New(grid.Opt{}), false},
		{"frame", frame.New(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, kit.IsHorizontalStack(tc.widget))
		})
	}
	require.False(t, kit.IsHorizontalStack(nil))
}
