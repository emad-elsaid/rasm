//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"errors"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestWindow_PresentGPU(t *testing.T) {
	for _, mode := range []string{selection.Auto, selection.D3D11} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv(selection.RendererEnv, mode)

			ctx := rasm.NewContext(rasm.Init(&textfield.TextField{Label: "Direct3D"}))

			defer ctx.Free()

			var reported []error

			ctx.OnRenderError = func(err error) { reported = append(reported, err) }

			w, err := NewWindow("Direct3D 11", ctx, 320, 180)
			require.NoError(t, err)

			defer w.Free()

			w.Show()
			w.Pump()
			require.Empty(t, reported)
			require.Equal(t, selection.D3D11, w.RendererName())
			require.True(t, w.Raster().SinkAttached())
			require.Positive(t, w.Frames())

			before := w.Frames()

			send := w.class.user.NewProc("SendMessageW")

			_, _, _ = send.Call(w.hwnd, 0x231, 0, 0)
			w.SetSize(387, 192)

			_, _, _ = send.Call(w.hwnd, 0xf, 0, 0)
			_, _, _ = send.Call(w.hwnd, 0x232, 0, 0)

			require.Empty(t, reported)
			require.Greater(t, w.Frames(), before)

			back, ok := w.backend.(interface{ ReadFrame() ([]uint32, error) })
			require.True(t, ok)
			pixels, err := back.ReadFrame()

			require.NoError(t, err)
			require.Len(t, pixels, 387*192)

			before = w.Frames()

			if mode == selection.Auto {
				failure := errors.New("submission failed")

				w.Raster().AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})

				ctx.FullDirty = true

				w.Request()
				require.NoError(t, w.RunFor(100*time.Millisecond))
				require.Len(t, reported, 1)
				require.ErrorIs(t, reported[0], failure)
			} else {
				w.backend.Close()
				require.ErrorContains(t, w.Present(nil, w.Raster()), "closed")
				require.Empty(t, reported)
			}

			require.False(t, w.Raster().SinkAttached())
			require.Equal(t, selection.Software, w.RendererName())
			w.Pump()
			require.Greater(t, w.Frames(), before)
			require.Len(t, w.Raster().Pixels(), 387*192)
		})
	}
}
