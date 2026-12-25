// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"
)

func TestRedundantTypeArgs(t *testing.T) {
	t.Run("inference preserves type arguments", func(t *testing.T) {
		const src = `package p
import "slices"
func id[T any](v T) T { return v }
func pair[A, B any](b B) {}
var a = id[int](1)
var b = id[int64](1)
var c = id[int]
var d = []func(int) int{id[int]}
func f() { pair[string, int](1) }
var e = slices.Clone[[]int]([]int{1})
var g = id[byte](uint8(1))
func h() func(int) int { return id[int] }
`

		path := filepath.Join(t.TempDir(), "p.go")
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

		pkgs, err := packages.Load(&packages.Config{Context: t.Context(), Mode: packages.LoadSyntax}, path)
		require.NoError(t, err)
		require.Len(t, pkgs, 1)
		require.Zero(t, packages.PrintErrors(pkgs))

		positions := redundantTypeArgs(pkgs[0])
		lines := make([]int, 0, len(positions))

		for _, pos := range positions {
			lines = append(lines, pos.Line)
		}

		require.Equal(t, []int{5, 8, 9, 10, 11, 12}, lines)
	})
	t.Run("repository", func(t *testing.T) {
		cfg := &packages.Config{
			Context: t.Context(), Dir: "../..", Mode: packages.LoadSyntax | packages.NeedForTest, Tests: true,
		}
		pkgs, err := packages.Load(cfg, "./...")
		require.NoError(t, err)
		require.NotEmpty(t, pkgs)
		require.Zero(t, packages.PrintErrors(pkgs))

		for _, pkg := range pkgs {
			if strings.HasSuffix(pkg.PkgPath, ".test") {
				continue
			}

			for _, pos := range redundantTypeArgs(pkg) {
				t.Errorf("%s: omit this inferred type argument", pos)
			}
		}
	})
}
