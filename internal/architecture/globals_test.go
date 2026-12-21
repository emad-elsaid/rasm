// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestGlobals(t *testing.T) {
	t.Run("shared comments cannot authorize runtime state", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"anim/a.go":         {Data: []byte("package anim\nvar clock = NewPlayer() // shared: playback")},
			"widgets/menu/a.go": {Data: []byte("package menu\nvar choices []string // shared: history")},
		})
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"anim/a.go:clock": false, "widgets/menu/a.go:choices": false}, names)
	})
	t.Run("justification", func(t *testing.T) {
		names, err := globals(
			fstest.MapFS{
				"pkg/a.go": {Data: []byte("package pkg\nvar (\na,b int\nc int // shared: process clock\n)\nvar _ = 0")},
			},
		)
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"pkg/a.go:a": false, "pkg/a.go:b": false, "pkg/a.go:c": true}, names)
	})
	t.Run("repository", func(t *testing.T) {
		current, err := globals(os.DirFS("../.."))
		require.NoError(t, err)

		for name, justified := range current {
			if !justified {
				t.Errorf("%s: use instance state; permitted globals require // shared: reason", name)
			}
		}
	})
}
