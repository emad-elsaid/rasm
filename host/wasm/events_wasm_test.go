//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/stretchr/testify/require"
)

func TestWindow_OnContextLost(t *testing.T) {
	ctx := rasm.NewContext(nil)
	defer ctx.Free()

	w := &Window{
		ctx: ctx, raster: gpu.NewRaster(8, 8), scale: dpr(),
		gpuBack: &webgl.Backend{}, frameScheduled: true,
	}
	old := js.Global().Get("document")

	defer js.Global().Set("document", old)

	js.Global().Set("document", js.Undefined())

	w.onContextLost(js.Value{}, nil)

	err := w.RunFor(time.Second)
	require.ErrorContains(t, err, "context lost")
	require.ErrorContains(t, err, "cannot replace")
	require.False(t, w.GPU())
}
