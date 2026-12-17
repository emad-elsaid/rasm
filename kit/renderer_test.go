// The frame renderer: its defaults and its frame boundary.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestNewRendererDefaults(t *testing.T) {
	rd := NewRenderer()
	require.Equal(t, float32(1), rd.TextScale)
	require.Equal(t, TextShadowStyle(), rd.Shadow)
	require.Equal(t, -1, rd.Underline)
	require.Nil(t, rd.R)
}

func TestSetTextShadowStyleIsTheNewRendererDefault(t *testing.T) {
	old := TextShadowStyle()
	defer SetTextShadowStyle(old)
	SetTextShadowStyle(3)
	require.Equal(t, 3, NewRenderer().Shadow)
}

func TestRendererFrameBoundary(t *testing.T) {
	rd := NewRenderer()
	r := gpu.NewRaster(40, 20)
	rd.BeginFrame(r, 40, 20)
	require.Same(t, r, rd.R)
	require.Equal(t, [4]int{0, 0, 40, 20}, rd.Clip)
	rd.ClipPush(5, 5, 10, 10)
	require.Equal(t, [4]int{5, 5, 15, 15}, rd.Clip)
	rd.EndFrame()
	require.Nil(t, rd.R)
	require.Zero(t, len(rd.stack))
	// measuring still works without a raster
	require.Positive(t, rd.FontSize())
}

func TestTextWidthUsesBackendMetrics(t *testing.T) {
	rd := NewRenderer()
	calls := 0
	r := gpu.NewRaster(1, 1)
	r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(_ string, _ int, _ float32, _ string) (float32, bool) {
		calls++

		return 321, true
	}})
	rd.BeginFrame(r, 1, 1)
	rd.EndFrame()

	require.Equal(t, float32(321), rd.TextWidth("long text", false))
	require.Equal(t, 1, calls)
}
