// SPDX-License-Identifier: GPL-3.0-or-later

package eyedropper

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestEyedropper_Press(t *testing.T) {
	ctx := rasm.NewContext(rasm.Init(&column.Column{}))
	defer ctx.Free()

	r := gpu.NewRaster(2, 2)
	_, drawErr := ctx.Render(r, 2, 2, true)
	require.NoError(t, drawErr)
	r.FillRect(1, 0, 1, 1, [4]float32{1, 0, 1, 1})

	var got [3]float32

	w := rasm.Init(&Eyedropper{
		Pick: func(rgb [3]float32) {
			require.Nil(t, ctx.Modal)

			got = rgb
		},
	})
	ctx.BeginModal(w)
	ctx.Press(1, 0, 0)
	require.Equal(t, [3]float32{1, 0, 1}, got)
}
