// SPDX-License-Identifier: GPL-3.0-or-later

package lamp

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestLamp_Press(t *testing.T) {
	a, b := rasm.Init(&Lamp{}), rasm.Init(&Lamp{})
	a.Press(nil)
	require.True(t, a.On)
	require.False(t, b.On)
	a.Press(nil)
	require.False(t, a.On)
}
