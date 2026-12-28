// SPDX-License-Identifier: GPL-3.0-or-later

package material

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestMaterial_SetFactor(t *testing.T) {
	m := rasm.Init(&Material{})
	m.SetFactor(func(float64, float64) float64 { return 0 })

	i := (m.sphere.H/2)*m.sphere.W + m.sphere.W/2
	before := m.sphere.PX[i]
	m.SetFactor(func(float64, float64) float64 { return 1 })
	require.NotEqual(t, before, m.sphere.PX[i])
}
