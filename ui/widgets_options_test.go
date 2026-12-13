// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestNumFacade(t *testing.T) {
	integer := widgets.Num("Count", 4)
	require.NotZero(t, integer.Flags&kit.NFInteger)
	require.Equal(t, 4.0, integer.Value)
	require.Equal(t, 1.0, integer.Step)
	decimal := widgets.Num("Amount", 0.4, widgets.NumberOpts{})
	require.Zero(t, decimal.Flags&kit.NFInteger)
	require.Equal(t, 0.4, decimal.Value)
	require.Equal(t, 0.1, decimal.Step)
	require.Panics(t, func() { widgets.Num("Count", 4, widgets.NumberOpts{}, widgets.NumberOpts{}) })
}
