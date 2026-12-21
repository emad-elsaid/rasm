//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"syscall/js"
	"testing"

	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/stretchr/testify/require"
)

func TestChooseRenderer(t *testing.T) {
	global := js.Global()
	defer global.Set("document", global.Get("document"))

	probes := 0
	create := js.FuncOf(func(js.Value, []js.Value) any {
		probes++

		return nil
	})

	defer create.Release()

	global.Set("document", map[string]any{"createElement": create})

	for _, mode := range []string{selection.Software, selection.Auto, selection.WebGL} {
		t.Run(mode, func(t *testing.T) {
			var requests []string

			get := js.FuncOf(func(_ js.Value, args []js.Value) any {
				requests = append(requests, args[0].String())

				return nil
			})
			defer get.Release()

			canvas := js.ValueOf(map[string]any{"getContext": get})
			back, cause, fatal := chooseRenderer(canvas, mode, nil)
			require.Nil(t, back)
			require.Zero(t, probes)

			if mode == selection.Software {
				require.Empty(t, requests)
				require.NoError(t, cause)
				require.NoError(t, fatal)

				return
			}

			require.Equal(t, []string{"webgl2", "webgl"}, requests)

			if mode == selection.WebGL {
				require.ErrorIs(t, fatal, webgl.ErrNoContext)
				require.NoError(t, cause)
			} else {
				require.ErrorIs(t, cause, webgl.ErrNoContext)
				require.NoError(t, fatal)
			}
		})
	}
}
