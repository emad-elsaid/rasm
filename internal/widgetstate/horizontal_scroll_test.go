// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/widgetstate"
	"github.com/stretchr/testify/require"
)

func TestHorizontalScroll_SetScrollX(t *testing.T) {
	w := &struct {
		rasm.Base
		widgetstate.HorizontalScroll
		widgetstate.VerticalScroll
		widgetstate.FactorValue
	}{}
	rasm.InitBase(w, &w.HorizontalScroll, &w.VerticalScroll, &w.FactorValue)
	w.SetScroll(8)
	w.SetScrollX(12)
	w.SetFactor(0.25)
	require.Equal(t, 8, w.Scroll)
	require.Equal(t, 12, w.ScrollX)
	require.InDelta(t, 0.25, w.Factor, 0)
}
