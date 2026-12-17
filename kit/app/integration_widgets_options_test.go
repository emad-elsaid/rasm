// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/stretchr/testify/require"
)

func TestNumberModes(t *testing.T) {
	integer := number.New("Count", 4, number.Opt{Integer: true})
	require.True(t, integer.Integer)
	require.Equal(t, 4.0, integer.Value)
	require.Equal(t, 1.0, integer.Step)
	decimal := number.New("Amount", 0.4, number.Opt{})
	require.False(t, decimal.Integer)
	require.Equal(t, 0.4, decimal.Value)
	require.Equal(t, 0.1, decimal.Step)
}
