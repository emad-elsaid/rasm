//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"syscall/js"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestProbeWebGL(t *testing.T) {
	released := 0
	lose := js.FuncOf(func(js.Value, []js.Value) any {
		released++

		return nil
	})

	defer lose.Release()

	extension := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if args[0].String() == "WEBGL_lose_context" {
			return map[string]any{"loseContext": lose}
		}

		return nil
	})
	defer extension.Release()

	version := "webgl2"
	context := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if args[0].String() == version {
			return map[string]any{"getExtension": extension}
		}

		return nil
	})

	defer context.Release()

	canvas := js.ValueOf(map[string]any{"getContext": context})
	require.True(t, probeWebGL(canvas))

	version = "webgl"

	require.True(t, probeWebGL(canvas))
	require.Equal(t, 2, released)

	version = ""

	require.False(t, probeWebGL(canvas))
}

func TestBackend_DrawMesh(t *testing.T) {
	b := &Backend{maxTexDim: 8}
	id := gpu.NewTexture(9, 1, nil, 0)
	require.NotNil(t, id)

	defer id.Free()

	v := []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}

	b.batch.Begin(8, 8)
	b.drawMesh(v, []uint32{0, 1, 2}, id, 0, 0, 0)
	require.ErrorContains(t, b.Err(), "mesh texture")
	require.Empty(t, b.batch.Draws())
}
