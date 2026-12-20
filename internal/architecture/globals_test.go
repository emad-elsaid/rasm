// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestGlobals(t *testing.T) {
	t.Run("justification", func(t *testing.T) {
		names, err := globals(
			fstest.MapFS{
				"pkg/a.go": {Data: []byte("package pkg\nvar (\na,b int\nc int // shared: process clock\n)\nvar _ = 0")},
			},
		)
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"pkg.a": false, "pkg.b": false, "pkg.c": true}, names)
	})
	if dir := os.Getenv("RASM_BASE_DIR"); dir != "" {
		t.Run("pull request", func(t *testing.T) {
			base, err := globals(os.DirFS(dir))
			require.NoError(t, err)
			current, err := globals(os.DirFS("../.."))
			require.NoError(t, err)

			for name, justified := range current {
				if _, exists := base[name]; !exists && !justified {
					t.Errorf("%s: use instance state or explain with // shared: reason", name)
				}
			}
		})
	}
}
