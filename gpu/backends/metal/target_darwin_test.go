//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestDevice_NewTarget(t *testing.T) {
	b, err := New()
	require.NoError(t, err)

	defer b.Close()

	r := gpu.NewRaster(8, 8)
	r.AttachSink(b.Sink())

	target, err := r.Device().NewTarget(4, 4)
	require.NoError(t, err)

	defer target.Close()

	r.BeginFrame(8, 8)
	require.NoError(t, target.Render(func(c gpu.Context) error {
		ctx, ok := c.(*Context)
		require.True(t, ok)

		pass := send(class("MTLRenderPassDescriptor"), "renderPassDescriptor")
		color := send(send(pass, "colorAttachments"), "objectAtIndexedSubscript:", 0)
		send(color, "setTexture:", ctx.Texture())
		send(color, "setClearColor:", clearColor{Green: 1, Alpha: 1})
		send(color, "setLoadAction:", 2)
		send(color, "setStoreAction:", 1)

		encoder := send(ctx.CommandBuffer(), "renderCommandEncoderWithDescriptor:", pass)
		send(encoder, "endEncoding")

		return nil
	}))
	require.NoError(t, r.DrawTarget(2, 2, 4, 4, target, 1))
	target.Close()
	require.NoError(t, r.EndFrame())

	pixels, err := b.ReadFrame()
	require.NoError(t, err)
	require.Zero(t, pixels[0])
	require.Equal(t, uint32(0xff00ff00), pixels[2*8+2])
}
