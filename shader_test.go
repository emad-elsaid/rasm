// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestRenderer_Shader(t *testing.T) {
	t.Run("ShaderFallback", func(t *testing.T) {
		r := gpu.NewRaster(6, 5)
		r.SetAlpha(true)

		rd := NewRenderer()
		rd.BeginFrame(r, 6, 5)

		defer rd.EndFrame()

		rect := Pixels(1, 1, 4, 3)
		require.ErrorIs(t, rd.Shader(rect, "", nil), gpu.ErrShaderUnavailable)
		rd.ClipPush(2, 1, 2, 2)

		err := rd.Shader(rect, "", nil, func(dst []byte, w, h int) {
			require.Equal(t, 4, w)
			require.Equal(t, 3, h)

			for i := range w * h {
				dst[i*4], dst[i*4+3] = 255, 128
				if i >= w {
					dst[i*4+2] = 255
				}
			}
		})
		require.NoError(t, err)
		rd.ClipPop()

		px := r.Pixels()

		require.Zero(t, px[6+1])
		require.Equal(t, uint32(0x80800000), px[6+2])
		require.Equal(t, uint32(0x80800080), px[12+3])
		require.Zero(t, px[18+3])
	})

	t.Run("ShaderReplayOwnsPixels", func(t *testing.T) {
		r := gpu.NewRaster(2, 1)
		commands := gpu.NewCommandBuffer()
		r.AttachSink(commands)
		r.SetAlpha(true)

		rd := NewRenderer()
		rd.BeginFrame(r, 2, 1)

		for x := range 2 {
			require.NoError(t, rd.Shader(Pixels(x, 0, 1, 1), "", nil, func(dst []byte, _, _ int) {
				dst[x], dst[3] = 255, 255
			}))
		}

		rd.EndFrame()
		r.DetachSink()

		replay := gpu.NewRaster(2, 1)
		require.NoError(t, commands.Replay(gpu.NewSoftwareBackend(replay)))
		require.Equal(t, []uint32{0xffff0000, 0xff00ff00}, replay.Pixels())
	})
}
