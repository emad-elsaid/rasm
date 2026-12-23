// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestViewport_PointerMove(t *testing.T) {
	t.Run("touch drag reaches renderer", func(t *testing.T) {
		var dragX int

		v := New(Opt{OnMove: func(e *input.Event) int {
			if e.Mods&input.Button1 != 0 {
				dragX = e.Lx
			}

			return 1
		}})
		ctx := rasm.NewContext(v)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(240, 160), 240, 160, true)
		require.NoError(t, drawErr)
		ctx.Touch(1, input.TouchDown, 40, 40, time.Millisecond, 0)
		ctx.Touch(1, input.TouchMove, 110, 40, 20*time.Millisecond, 0)
		ctx.Touch(1, input.TouchUp, 110, 40, 40*time.Millisecond, 0)
		require.Equal(t, 110, dragX)
		require.Nil(t, ctx.Grab)
	})
}

func TestViewport_Draw(t *testing.T) {
	t.Run("software clips fallback", func(t *testing.T) {
		r := gpu.NewRaster(16, 16)
		rd := rasm.NewRenderer()
		rd.BeginFrame(r, 16, 16)
		rd.ClipReset(16, 16)

		v := New(Opt{
			Render: func(gpu.Context) error {
				t.Fatal("software invoked native renderer")

				return nil
			},
			Fallback: func(rd *rasm.Renderer, rect image.Rectangle, err error) {
				require.ErrorIs(t, err, gpu.ErrNoDevice)
				require.Equal(t, rasm.Pixels(4, 4, 8, 8), rect)
				rd.Fill(0, 0, 16, 16, [4]uint8{255, 0, 0, 255})
			},
		})

		v.X, v.Y, v.W, v.H = 4, 4, 8, 8
		v.Draw(rd)
		rd.EndFrame()

		require.Equal(t, uint32(0xff0000), r.Pixels()[8*16+8])
		require.Zero(t, r.Pixels()[8*16+3])
	})
}
