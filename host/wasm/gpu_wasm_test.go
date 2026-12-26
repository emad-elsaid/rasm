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

func TestWindow_ChooseRenderer(t *testing.T) {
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

			w := &Window{canvas: js.ValueOf(map[string]any{"getContext": get})}
			plan, _, err := canvasPlan(mode)
			require.NoError(t, err)

			cause, fatal := w.chooseRenderer(plan)
			require.Nil(t, w.gpuBack)
			require.Zero(t, probes)

			if mode == selection.Software {
				require.Empty(t, requests)
				require.NoError(t, cause)
				require.NoError(t, fatal)

				return
			}

			if mode == selection.WebGL {
				require.Equal(t, []string{"webgl2", "webgl"}, requests)
				require.ErrorIs(t, fatal, webgl.ErrNoContext)
				require.NoError(t, cause)
			} else {
				require.ErrorIs(t, cause, webgl.ErrNoContext)
				require.NoError(t, fatal)
			}
		})
	}

	for name, created := range map[string]bool{"HostCanvas": true, "PageCanvas": false} {
		t.Run(name, func(t *testing.T) {
			var targets []js.Value

			get := js.FuncOf(func(el js.Value, _ []js.Value) any {
				targets = append(targets, el)

				return nil
			})

			defer get.Release()

			next := js.ValueOf(map[string]any{"getContext": get})
			clone := js.FuncOf(func(js.Value, []js.Value) any { return next })

			defer clone.Release()

			var mounted js.Value

			replace := js.FuncOf(func(_ js.Value, args []js.Value) any {
				mounted = args[0]

				return nil
			})

			defer replace.Release()

			first := js.ValueOf(map[string]any{"getContext": get, "cloneNode": clone, "replaceWith": replace})
			w := &Window{canvas: first, created: created}
			candidate := selection.RendererOption{Name: selection.WebGL, Driver: webgl.Driver{}, Available: true}

			_, err := w.chooseRenderer([]selection.RendererOption{candidate, candidate})
			require.ErrorIs(t, err, webgl.ErrNoContext)
			require.Len(t, targets, 4)
			require.True(t, targets[0].Equal(first))
			require.Equal(t, created, targets[2].Equal(next))
			require.Equal(t, created, mounted.Equal(next))
			require.True(t, w.canvas.Equal(targets[2]))
		})
	}
}
