// SPDX-License-Identifier: GPL-3.0-or-later

package lamp

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestLamp_Init(t *testing.T) {
	light := rasm.Init(&Lamp{On: true, Glow: 0, Hue: 0})
	require.Zero(t, light.Glow)
	require.Zero(t, light.Hue)
}

func TestLamp_Press(t *testing.T) {
	a, b := rasm.Init(&Lamp{}), rasm.Init(&Lamp{})
	a.Press(nil)
	require.True(t, a.On)
	require.False(t, b.On)
	a.Press(nil)
	require.False(t, a.On)
}
