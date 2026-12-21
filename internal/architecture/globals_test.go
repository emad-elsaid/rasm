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
	t.Run("runtime constructors and test injection", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"cmd/main.go":     {Data: []byte("package main\nvar writer = writeGIF // shared: test hook")},
			"gpu/draw.go":     {Data: []byte("package gpu\nvar cache = NewCache() // shared: frames")},
			"pkg/a_test.go":   {Data: []byte("package pkg\nvar rd = rasm.NewRenderer() // shared: tests")},
			"host/driver.go":  {Data: []byte("package host\nvar probe func() bool // shared: tests")},
			"host/browser.go": {Data: []byte("package host\nvar canvas = \"app\" // shared: default")},
			"host/state.go":   {Data: []byte("package host\nvar g hostState // shared: windows")},
			"pkg/local.go":    {Data: []byte("package pkg\nvar cache = newCache() // shared: frames")},
			"pkg/map.go":      {Data: []byte("package pkg\nvar callbacks = make(map[string]func()) // shared: hooks")},
		})
		require.NoError(t, err)
		require.Len(t, names, 8)

		for name, allowed := range names {
			require.False(t, allowed, name)
		}
	})
	t.Run("indirect runtime state", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"pkg/a.go": {Data: []byte("package pkg\nvar writer = pkg.WriteGIF // shared: hook")},
			"pkg/b.go": {Data: []byte("package pkg\nvar cache = &Cache{} // shared: frames")},
		})
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"pkg/a.go:writer": false, "pkg/b.go:cache": false}, names)
	})
	t.Run("justification", func(t *testing.T) {
		names, err := globals(
			fstest.MapFS{
				"pkg/a.go": {
					Data: []byte("package pkg\nvar (\na,b int\nc atomic.Uint64 // shared: process clock\n)\nvar _ = 0"),
				},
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
