//go:build linux || (windows && live) || (darwin && !ios && integration)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/stretchr/testify/require"
)

func openDemo(t *testing.T, driver string) (*app.App, func(int, int) []uint32) {
	t.Helper()
	a, v := newDemo()
	t.Cleanup(a.Close)
	t.Cleanup(func() {
		require.Nil(t, v.scene)
		require.Nil(t, v.target)
	})
	sink, read := openBackend(t, driver)
	r := gpu.NewRaster(800, 600)
	r.AttachSink(sink)

	return a, func(w, h int) []uint32 {
		a.Ctx.Render(r, w, h, true)
		require.NoError(t, v.err)
		pixels, err := read(w * h)
		require.NoError(t, err)

		return pixels
	}
}

func TestNewDemo(t *testing.T) {
	for _, driver := range drivers() {
		t.Run(driver, func(t *testing.T) {
			a, render := openDemo(t, driver)
			v := a.Root.Child(1).(*viewport)
			first := render(800, 600)
			require.NotNil(t, v.scene)
			require.False(t, v.dirty)
			require.Greater(t, v.H, 480)
			require.Greater(t, first[300*800+400]>>16&255, uint32(60))
			a.Ctx.Press(400, 300, 0)
			a.Ctx.Motion(490, 330, 0)
			a.Ctx.Release(490, 330, 0)
			turned := render(800, 600)
			require.False(t, v.spinning)
			require.NotEqual(t, first[300*800+400], turned[300*800+400])
			require.Equal(t, turned, render(800, 600))
			a.Ctx.Wheel(400, 300, 1, 0)
			require.Greater(t, v.zoom, float32(1))
			render(640, 480)
			width, height := v.target.Size()
			require.Equal(t, v.W, width)
			require.Equal(t, v.H, height)

			click := func(n int) {
				b := a.Root.Child(0).BaseWidget().Child(n).BaseWidget()
				x, y := b.X+b.W/2, b.Y+b.H/2
				a.Ctx.Press(x, y, 0)
				a.Ctx.Release(x, y, 0)
				render(640, 480)
			}
			click(1)
			require.True(t, v.spinning)
			click(1)
			require.False(t, v.spinning)
			click(2)
			require.Zero(t, v.yaw)
			require.Zero(t, v.pitch)
			require.Equal(t, float32(1), v.zoom)
		})
	}
}
