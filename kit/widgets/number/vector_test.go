// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestVectorFieldNotifications(t *testing.T) {
	var changes [][]float64
	w := NewVectorField("Position", []float64{1, 2}, VectorOpts{
		OnChange: func(v []float64) { changes = append(changes, v) },
	})
	ctx := kit.NewContext(w)
	defer ctx.Free()
	kit.Bind(ctx)

	w.SetValuesSilent([]float64{3})
	require.Empty(t, changes)
	require.Equal(t, []float64{3, 2}, w.Values())

	w.SetValues([]float64{4, 5})
	w.fields[1].SetValue(6)
	require.Equal(t, [][]float64{{4, 5}, {4, 6}}, changes)
}
