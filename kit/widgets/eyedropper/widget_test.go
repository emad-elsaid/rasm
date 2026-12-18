// SPDX-License-Identifier: GPL-3.0-or-later

package eyedropper

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestEyedropper_Press(t *testing.T) {
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	r := gpu.NewRaster(2, 2)
	ctx.Render(r, 2, 2, true)
	r.FillRect(1, 0, 1, 1, [4]float32{1, 0, 1, 1})
	var got [3]float32
	w := New(func(rgb [3]float32) {
		require.Nil(t, ctx.Modal)
		got = rgb
	})
	ctx.BeginModal(w)
	ctx.Press(1, 0, 0)
	require.Equal(t, [3]float32{1, 0, 1}, got)
}
