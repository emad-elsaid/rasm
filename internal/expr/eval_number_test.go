// SPDX-License-Identifier: GPL-3.0-or-later

package expr

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvalNumber(t *testing.T) {
	v, ok := EvalNumber("2*pi")
	require.True(t, ok)
	require.InDelta(t, 6.28318, v, 1e-4)

	_, ok = EvalNumber("nope(")
	require.False(t, ok)
}
