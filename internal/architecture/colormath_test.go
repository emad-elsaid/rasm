// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestColorMath(t *testing.T) {
	t.Chdir("../..")

	files := token.NewFileSet()

	t.Run("Rules", func(t *testing.T) {
		for _, tc := range []struct {
			src  string
			want bool
		}{
			{"func convert(h, s, v float32) (r, g, b float32)", true},
			{"func gray(r, g, b float64) float64", true},
			{"func pack(r, g, b float32) uint32", true},
			{"func mix(a,b,c colors.Color) { for k := range 4 { c[k] = a[k] + (b[k]-a[k])*t } }", true},
			{"func mix(a,b,c colors.Color) { for k := range c { c[k] = a[k] + (b[k]-a[k])*t } }", true},
			{"func mix(a,b,c [4]float32) { for k := range 4 { c[k] = a[k] + (b[k]-a[k])*t } }", false},
			{"func fade() { c.A = uint8(float32(c.A)*alpha) }", true},
			{"func half() { c.A /= 2 }", true},
			{"func f(x int) ()", false},
			{"func cross(x, y [3]float32) [3]float32", false},
			{"func f(a, b, c [3]float32) [3]float32", false},
			{"func choose(x, y color.NRGBA) color.NRGBA { return x }", false},
			{"func f() { c := color.NRGBA{a.R/2, a.G/2, a.B/2, 255} }", true},
			{"func f() { c := color.NRGBA{byte(p>>16), byte(p>>8), byte(p), 255} }", true},
			{"func f() { c := uint32(a.R)<<16 | uint32(a.G)<<8 | uint32(a.B) }", true},
			{"func f() { c := colors.Shade(theme.Text, 5); c.A = 128 }", false},
			{"func f(x, y, z float32) (float32, float32, float32)", false},
		} {
			file, err := parser.ParseFile(files, "", "package sample\n"+tc.src, parser.SkipObjectResolution)
			require.NoError(t, err)

			found := false

			colorMath(file, func(token.Pos, string) { found = true })
			require.Equal(t, tc.want, found, tc.src)
		}
	})
	t.Run("Repository", func(t *testing.T) {
		walkGoFiles(t, func(path string) {
			if filepath.Dir(path) == "colors" || strings.HasSuffix(path, "_test.go") {
				return
			}

			file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
			require.NoError(t, err)

			colorMath(file, func(pos token.Pos, reason string) {
				t.Errorf("%s: %s belongs in colors", files.Position(pos), reason)
			})
		})
	})
}
