//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	field "github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestWindow_PresentGPU(t *testing.T) {
	for _, mode := range []string{selection.Auto, selection.D3D11} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv(selection.RendererEnv, mode)
			ctx := kit.NewContext(field.New("Direct3D", "", field.Opt{}))
			defer ctx.Free()
			w, err := NewWindow("Direct3D 11", ctx, 320, 180)
			require.NoError(t, err)
			defer w.Free()
			w.Show()
			w.Pump()
			require.NoError(t, w.GPUErr())
			require.Equal(t, selection.D3D11, w.RendererName())
			require.True(t, w.Raster().SinkAttached())
			require.Positive(t, w.Frames())
			before := w.Frames()
			send := user.NewProc("SendMessageW")
			_, _, _ = send.Call(w.hwnd, 0x231, 0, 0)
			w.SetSize(387, 192)
			_, _, _ = send.Call(w.hwnd, 0xf, 0, 0)
			_, _, _ = send.Call(w.hwnd, 0x232, 0, 0)
			require.NoError(t, w.GPUErr())
			require.Greater(t, w.Frames(), before)
			pixels, err := w.backend.ReadFrame()
			require.NoError(t, err)
			require.Equal(t, 387*192, len(pixels))
			w.backend.Close()
			w.Present(nil, w.Raster())
			require.Error(t, w.GPUErr())
			require.False(t, w.Raster().SinkAttached())
			require.Equal(t, selection.Software, w.RendererName())
			before = w.Frames()
			w.Pump()
			require.Greater(t, w.Frames(), before)
			require.Len(t, w.Raster().Pixels(), 387*192)
		})
	}
}
