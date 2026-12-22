//go:build js && wasm && live

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"syscall/js"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestDevice_NewTarget(t *testing.T) {
	for _, version := range []string{"webgl", "webgl2"} {
		t.Run(version, func(t *testing.T) {
			canvas := js.Global().Get("document").Call("createElement", "canvas")
			require.True(t, canvas.Call("getContext", version).Truthy())

			b, err := NewFromElementWithConfig(canvas, Config{NoText: true, PreserveDrawingBuffer: true})
			require.NoError(t, err)

			defer b.Close()

			r := gpu.NewRaster(8, 8)
			r.AttachSink(b.Sink())

			closed := false

			r.Device().OnClose(func() { closed = true })

			target, err := r.Device().NewTarget(4, 4)
			require.NoError(t, err)

			defer target.Close()

			r.BeginFrame(8, 8)
			require.NoError(t, target.Render(func(c gpu.Context) error {
				ctx, ok := c.(*Context)
				require.True(t, ok)

				gl := ctx.GL()
				gl.Call("clearColor", 0, 1, 0, 1)
				gl.Call("clear", glColorBufferBit)
				gl.Call("disable", glBlend)
				gl.Call("activeTexture", glTexture0+1)
				gl.Call("colorMask", false, false, false, false)

				gl.Call("enable", 0x0B44)
				gl.Call("cullFace", 0x0408)
				gl.Call("enable", 0x80a0)
				gl.Call("sampleCoverage", 0, false)

				if b.webgl2 {
					gl.Call("vertexAttribDivisor", gl.Call("getAttribLocation", b.prog, "a_pos"), 1)
				} else if ext := gl.Call("getExtension", "ANGLE_instanced_arrays"); ext.Truthy() {
					ext.Call("vertexAttribDivisorANGLE", gl.Call("getAttribLocation", b.prog, "a_pos"), 1)
				}

				gl.Call("useProgram", js.Null())

				return nil
			}))
			require.NoError(t, r.DrawTarget(2, 2, 4, 4, target, 1))
			target.Close()
			require.NoError(t, r.EndFrame())

			pixel, ok := b.sample(3, 3)
			require.True(t, ok)
			require.Equal(t, uint32(0x00ff00), pixel)
			require.False(t, closed)

			b.Close()
			require.True(t, closed)
		})
	}
}
