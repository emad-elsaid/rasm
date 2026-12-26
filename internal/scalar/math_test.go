// SPDX-License-Identifier: GPL-3.0-or-later

package scalar

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClamp(t *testing.T) {
	require.Equal(t, -1, Clamp(-2, 0, -1))
	require.Equal(t, time.Second, Clamp(time.Minute, 0, time.Second))
	require.Equal(t, uint64(math.MaxUint64-1), Clamp(uint64(math.MaxUint64), 0, math.MaxUint64-1))
	require.True(t, math.IsNaN(Clamp(math.NaN(), 0, 1)))
	require.True(t, math.Signbit(Clamp(math.Copysign(0, -1), 0, 1)))
	require.InDelta(t, 1, Clamp(float32(math.Inf(1)), 0, 1), 0)
}
