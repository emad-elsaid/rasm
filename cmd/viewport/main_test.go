//go:build linux || (windows && live) || (darwin && !ios && integration)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/stretchr/testify/require"
)

func TestNewDemo(t *testing.T) {
	for _, driver := range drivers() {
		t.Run(driver, func(t *testing.T) {
			a, v, render := openDemo(t, driver)
			first := render(800, 600)

			require.NotNil(t, v.scene)
			require.Greater(t, v.view.Box().H, 480)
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

			resized := render(640, 480)
			require.Greater(t, resized[240*640+320]>>16&255, uint32(60))

			click := func(n int) {
				b := a.Ctx.Root.Child(0).BaseWidget().Child(n).BaseWidget()
				x, y := b.Box().X+b.Box().W/2, b.Box().Y+b.Box().H/2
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
			require.InDelta(t, 1, v.zoom, 0)
		})

		t.Run(driver+"/retained target", func(t *testing.T) {
			sink, read := openBackend(t, driver)
			r := gpu.NewRaster(64, 64)
			r.AttachSink(sink)

			v := &demo{zoom: 1}

			var sizes [][2]int

			failures, closed := 0, 0
			view := rasm.Init(&viewport.Viewport{
				Render: func(c gpu.Context) error {
					w, h := c.Target().Size()

					sizes = append(sizes, [2]int{w, h})

					if len(sizes) == 1 {
						return gpu.ErrTarget
					}

					return v.render(c)
				},
				Fallback: func(_ *rasm.Renderer, _ image.Rectangle, err error) {
					require.ErrorIs(t, err, gpu.ErrTarget)

					failures++
				},
				Close: func(d gpu.Device) {
					closed++

					v.close(d)
				},
			})
			parent := rasm.Init(&column.Column{Content: []rasm.Widget{view}})
			ctx := rasm.NewContext(parent)

			defer ctx.Free()

			draw := func(w int, full bool) {
				regions, drawErr := ctx.Render(r, w, 64, full)
				require.NoError(t, drawErr)
				require.Positive(t, regions)

				_, err := read(w * 64)
				require.NoError(t, err)
			}
			draw(64, true)
			draw(64, true)
			draw(64, true)
			view.Invalidate()
			draw(64, false)
			require.Len(t, sizes, 2)

			requests := 0

			ctx.SetHost(rasm.HostFuncs{RequestFunc: func() { requests++ }})

			v.view, v.spinning = view, true
			v.frame()
			require.Equal(t, 1, requests)
			require.False(t, ctx.LayoutDirty)
			draw(64, false)
			require.Len(t, sizes, 3)

			for _, redraw := range []func(){view.Redraw, parent.Redraw, ctx.Redraw} {
				before := len(sizes)

				redraw()
				require.True(t, ctx.LayoutDirty)
				draw(64, false)
				require.Len(t, sizes, before+1)
				draw(64, true)
				require.Len(t, sizes, before+1)
			}

			draw(48, true)
			require.Equal(t, 1, failures)

			h := view.Box().H

			require.Equal(t, [][2]int{{64, h}, {64, h}, {64, h}, {64, h}, {64, h}, {64, h}, {48, h}}, sizes)
			view.Destroy()
			view.Destroy()
			require.Equal(t, 1, closed)
			require.Nil(t, v.scene)
		})
	}
}

func openDemo(t *testing.T, driver string) (*app.Window, *demo, func(int, int) []uint32) {
	t.Helper()

	a, v := newDemo()
	t.Cleanup(a.Close)
	t.Cleanup(func() {
		require.Nil(t, v.scene)
	})

	sink, read := openBackend(t, driver)
	r := gpu.NewRaster(800, 600)
	r.AttachSink(sink)

	return a, v, func(w, h int) []uint32 {
		_, drawErr := a.Ctx.Render(r, w, h, true)
		require.NoError(t, drawErr)
		require.NoError(t, v.err)

		pixels, err := read(w * h)
		require.NoError(t, err)

		return pixels
	}
}
