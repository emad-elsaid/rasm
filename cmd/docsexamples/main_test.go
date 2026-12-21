// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrograms(t *testing.T) {
	t.Run("ProgramsIncludeShowcaseAndEveryExample", func(t *testing.T) {
		root, err := moduleRoot()
		require.NoError(t, err)

		all, err := programs(root, "")
		require.NoError(t, err)

		byName := map[string]string{}
		for _, p := range all {
			byName[p.name] = p.pkg
		}

		require.Equal(t, "./cmd/showcase", byName["showcase"])
		require.Equal(t, "./cmd/viewport", byName["viewport"])
		require.Equal(t, "./docs/examples/hello", byName["hello"])
		require.NotContains(t, byName, "example", "the shared harness is not a program")

		entries, err := os.ReadDir(filepath.Join(root, "docs", "examples"))
		require.NoError(t, err)

		for _, e := range entries {
			if e.IsDir() && e.Name() != "example" {
				require.Contains(t, byName, e.Name())
			}
		}

		for name, pkg := range byName {
			require.DirExists(t, filepath.Join(root, pkg), name)
		}
	})

	t.Run("ProgramsOnlyFilters", func(t *testing.T) {
		root, err := moduleRoot()
		require.NoError(t, err)

		one, err := programs(root, "showcase")
		require.NoError(t, err)
		require.Equal(t, []program{{name: "showcase", pkg: "./cmd/showcase"}}, one)

		one, err = programs(root, "hello")
		require.NoError(t, err)
		require.Equal(t, []program{{name: "hello", pkg: "./docs/examples/hello"}}, one)

		_, err = programs(root, "no-such-program")
		require.ErrorContains(t, err, "no-such-program")
	})
}
