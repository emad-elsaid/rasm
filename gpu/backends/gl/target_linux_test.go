//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestDevice_NewTarget(t *testing.T) {
	b := headlessBackend(t, Config{})
	defer b.Close()

	r := gpu.NewRaster(8, 8)
	r.AttachSink(b.Sink())

	d, ok := r.Device().(*Device)
	require.True(t, ok)

	target, err := d.NewTarget(8, 8)
	require.NoError(t, err)

	defer target.Close()

	r.BeginFrame(8, 8)
	r.FillRect(0, 0, 8, 8, [4]float32{0, 0, 1, 1})
	require.NoError(t, target.Render(func(c gpu.Context) error {
		ctx, ok := c.(*Context)
		require.True(t, ok)
		require.NotZero(t, ctx.Framebuffer())

		b.gl.clearColor(1, 0, 0, 1)
		b.gl.clear(glColorBufferBit)
		b.gl.enable(glScissorTest)
		b.gl.scissor(0, 0, 8, 4)
		b.gl.clearColor(0, 1, 0, 1)
		b.gl.clear(glColorBufferBit)
		b.gl.disable(glBlend)
		b.gl.useProgram(0)

		return nil
	}))
	r.RoundRect(1, 1, 6, 6, 2, [4]float32{1, 1, 1, 1})
	require.NoError(t, r.DrawTarget(0, 0, 8, 8, target, 0.5))
	r.RoundRect(2, 4, 4, 3, 1, [4]float32{0, 0, 1, 1})

	changed, err := target.Resize(4, 4)
	require.NoError(t, err)
	require.True(t, changed)
	require.ErrorIs(t, r.DrawTarget(0, 0, 8, 8, target, 1), gpu.ErrTarget)

	retired := false

	d.Retire(func() { retired = true })
	require.False(t, retired)
	require.NoError(t, r.EndFrame())
	require.True(t, retired)

	pixels := make([]uint32, 64)

	require.NoError(t, b.ReadFrame(pixels))
	require.InDelta(t, 128, pixels[0]>>16&255, 1)
	require.InDelta(t, 128, pixels[0]&255, 1)
	require.InDelta(t, 128, pixels[2*8+3]>>8&255, 1)
	require.Equal(t, uint32(0x0000ff), pixels[5*8+3])
	require.InDelta(t, 128, pixels[63]>>8&255, 1)
	require.Zero(t, pixels[63]>>16&255)
}

func TestDevice_OnClose(t *testing.T) {
	b := headlessBackend(t, Config{})
	defer b.Close()

	r := gpu.NewRaster(8, 8)
	r.AttachSink(b.Sink())

	d, ok := r.Device().(*Device)
	require.True(t, ok)

	target, err := d.NewTarget(8, 8)
	require.NoError(t, err)

	var fb uint32

	r.BeginFrame(8, 8)
	require.NoError(t, target.Render(func(c gpu.Context) error {
		ctx, ok := c.(*Context)
		require.True(t, ok)

		fb = ctx.Framebuffer()

		b.gl.clear(glColorBufferBit)

		return nil
	}))
	require.NoError(t, r.EndFrame())

	called := false

	d.OnClose(func() {
		require.NotZero(t, d.Handle())

		var isFramebuffer func(uint32) uint8

		purego.RegisterFunc(&isFramebuffer, d.ProcAddr("glIsFramebuffer"))
		require.NotZero(t, isFramebuffer(fb))
		d.Retire(func() { called = true })
		require.NotZero(t, isFramebuffer(fb))
	})
	b.Close()
	require.True(t, called)
	require.Zero(t, d.Handle())
}
