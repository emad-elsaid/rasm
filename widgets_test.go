// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/stretchr/testify/require"
)

func renderRig(t *testing.T) (*rasm.Context, *gpu.Raster, *rasm.Base) {
	t.Helper()

	r := gpu.NewRaster(200, 100)
	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)
	root.Add(label.New("Hello render", label.Opt{}))

	return ctx, r, root
}

func TestContext_Configure(t *testing.T) {
	ctx, r, root := renderRig(t)
	require.True(t, ctx.Configure(200, 100))
	require.False(t, ctx.Configure(200, 100))
	require.Equal(t, 200, ctx.WinW)
	require.Equal(t, 100, ctx.WinH)
	require.True(t, ctx.Configure(240, 120))
	require.Equal(t, 240, ctx.WinW)
	require.True(t, root.W >= 240 || ctx.LayoutDirty)

	_ = r
}

func TestIsHorizontalStack(t *testing.T) {
	cases := []struct {
		name   string
		widget rasm.Widget
		want   bool
	}{
		{"row", row.New(row.Opt{}), true},
		{"split", split.New(nil, nil, split.Opt{}), true},
		{"column", column.New(column.Opt{}), false},
		{"grid", grid.New(grid.Opt{}), false},
		{"frame", frame.New(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, rasm.IsHorizontalStack(tc.widget))
		})
	}

	require.False(t, rasm.IsHorizontalStack(nil))
}
