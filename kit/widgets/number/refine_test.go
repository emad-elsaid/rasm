// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntInfersInteger(t *testing.T) {
	n := NewInt("Count", 5, NumberOpts{})
	require.Equal(t, "number", n.Type())
	require.InDelta(t, 5, n.Value, 1e-9)
	require.True(t, n.Integer)
	require.InDelta(t, 1, n.Step, 1e-9)
	require.Equal(t, 0, n.Precision)

	// explicit options still win
	n = NewInt("Count", 2, NumberOpts{Precision: new(2), Step: new(0.5)})
	require.InDelta(t, 0.5, n.Step, 1e-9)
	require.Equal(t, 2, n.Precision)
	require.True(t, n.Integer)

	// Num infers integer mode from an int value, and not from a float
	n = NewNum("Count", 4, NumberOpts{})
	require.True(t, n.Integer)
	require.InDelta(t, 4, n.Value, 1e-9)
	n = NewNum("Amount", 0.4, NumberOpts{})
	require.False(t, n.Integer)
	require.InDelta(t, 0.1, n.Step, 1e-9)
	require.Equal(t, 3, n.Precision)
}

func TestEvalNumber(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.283185, v, 1e-5)
	v, ok = EvalNumber("1/3 + 2^2")
	require.True(t, ok)
	require.InDelta(t, 1.0/3+4, v, 1e-9)
	_, ok = EvalNumber("not a number")
	require.False(t, ok)
	_, ok = EvalNumber("1/0")
	require.False(t, ok)
	_, ok = EvalNumber("sqrt(-1)")
	require.False(t, ok)
}
