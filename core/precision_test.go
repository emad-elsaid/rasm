// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the search and precision ports.

package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalcFloatPrecision(t *testing.T) {
	require.Equal(t, 2, CalcFloatPrecision(2, 0.5))     // not a small value
	require.Equal(t, 2, CalcFloatPrecision(2, 0.0))     // zero: unchanged
	require.Equal(t, 4, CalcFloatPrecision(2, 0.00001)) // the round-digit case
	require.Equal(t, 6, CalcFloatPrecision(2, 0.0000123456))
	require.Equal(t, 6, CalcFloatPrecision(6, 0.00001)) // prec wins when larger
	require.Equal(t, 6, CalcFloatPrecision(99, 5.0))    // clamped to the max
}
