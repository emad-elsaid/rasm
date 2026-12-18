// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestAttach(t *testing.T) {
	b := button.New("Pick", button.Opt{})
	ctx := coretest.Bind(column.New(column.Opt{}, b))
	defer ctx.Free()
	r := gpu.NewRaster(200, 100)
	i := Attach(ctx, r)
	defer i.Close()
	i.Strict = true
	ctx.Render(r, 200, 100, true)
	require.Equal(t, 20000, i.Last.Pixels)
	require.Positive(t, i.Last.Layouts)
	require.Positive(t, i.Last.Draws)
	ctx.Emit(b, kit.EvClick, nil, 0, 0)
	i.Refresh()
	require.Contains(t, i.history.Text, "ClickEvent")

	panel := coretest.Bind(i.Panel)
	defer panel.Free()
	dst := gpu.NewRaster(600, 500)
	panel.Render(dst, 600, 500, true)
	x := i.preview.X + (b.X+b.W/2)*i.preview.W/200
	y := i.preview.Y + (b.Y+b.H/2)*i.preview.H/100
	panel.Press(x, y, 0)
	panel.Release(x, y, 0)
	require.Same(t, &b.Base, i.Selected)
	require.Contains(t, i.info.Text, "clip:")
	panel.Render(dst, 600, 500, false)
	ctx.Render(r, 200, 100, false)
	require.Zero(t, i.Last.Draws)
	require.Empty(t, i.Last.Regions)
	i.Close()
	require.Nil(t, ctx.Trace)
}
