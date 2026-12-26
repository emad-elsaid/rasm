// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/widgetstate"
	"github.com/stretchr/testify/require"
)

func TestSelection_SetCurrent(t *testing.T) {
	w := &struct {
		rasm.Base
		widgetstate.Selection
		widgetstate.ChoiceItems
		widgetstate.ItemIndex
		widgetstate.HoverIndex
	}{}
	rasm.InitBase(w, &w.Selection, &w.ChoiceItems, &w.ItemIndex, &w.HoverIndex)
	require.Equal(t, -1, w.Hot)

	w.SetValue(4)
	w.SetItems([]string{"A", "B"})
	require.InDelta(t, 1, w.Value, 0)

	w.SetCurrent(1)
	w.SetValueSilent(0)
	require.Zero(t, w.Value)
	require.Equal(t, 1, w.Current)
}
