//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"testing"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestDevice_NewTarget(t *testing.T) {
	b, err := New(0)
	require.NoError(t, err)

	defer b.Close()

	r := gpu.NewRaster(8, 8)
	r.AttachSink(b.Sink())

	d, ok := r.Device().(*Device)
	require.True(t, ok)

	target, err := d.NewTarget(4, 4)
	require.NoError(t, err)

	defer target.Close()

	r.BeginFrame(8, 8)
	require.NoError(t, target.Render(func(c gpu.Context) error {
		ctx, ok := c.(*Context)
		require.True(t, ok)
		require.NotEqual(t, uintptr(unsafe.Pointer(b.context)), ctx.DeviceContext())

		color := [4]float32{0, 1, 0, 1}
		b.deferred.call(clearRenderTargetView, ctx.RenderTargetView(), uintptr(unsafe.Pointer(&color)))

		return nil
	}))
	require.NoError(t, r.DrawTarget(2, 2, 4, 4, target, 1))
	target.Close()
	r.FillRect(3, 3, 2, 2, [4]float32{1, 0, 0, 1})
	require.NoError(t, r.EndFrame())

	pixels, err := b.ReadFrame()

	require.NoError(t, err)
	require.Zero(t, pixels[0])
	require.Equal(t, uint32(0xff00ff00), pixels[2*8+2])
	require.Equal(t, uint32(0xffff0000), pixels[3*8+3])
}
