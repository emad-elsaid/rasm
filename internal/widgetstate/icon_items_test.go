// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate_test

import (
	"testing"

	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/stretchr/testify/require"
)

func TestIconItems_SetIcons(t *testing.T) {
	w := list.New(nil, 0, list.Opt{})
	input := []icons.Icon{icons.Add(), {}, icons.Remove()}
	w.SetIcons(input)

	input[0] = icons.Icon{}

	require.Equal(t, icons.Add(), w.ItemIconAt(0))
	require.Equal(t, icons.Remove(), w.ItemIconAt(2))

	for _, i := range []int{-1, 1, 3} {
		require.True(t, w.ItemIconAt(i).IsZero())
	}
}
