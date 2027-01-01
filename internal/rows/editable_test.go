// SPDX-License-Identifier: GPL-3.0-or-later

package rows_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/stretchr/testify/require"
)

func TestEditable_BeginRename(t *testing.T) {
	w := rasm.Init(&list.List{Items: append(make([]string, 9), strings.Repeat("abcdefghij", 6))})
	w.BeginRename(9)

	s := coretest.New(w, 100, 100)

	defer s.Close()

	require.Nil(t, s.Ctx.Focus)
	require.False(t, w.Ime().CaretValid)
	w.ScrollRowIntoView(9)
	s.Ctx.Layout()
	require.True(t, w.Ime().CaretValid)
	require.Equal(t, w.RowY(9), w.Ime().CaretY)
	require.Positive(t, w.Edit.Scroll)

	scroll := w.Edit.Scroll

	r := s.Frame()

	require.True(t, w.Ime().CaretValid)
	require.InDelta(t, scroll, w.Edit.Scroll, 1e-6)
	w.SetView(0, 0)

	_, err := s.Ctx.Render(r, 100, 100, false)
	require.NoError(t, err)
	require.False(t, w.Ime().CaretValid)
	require.True(t, slices.Equal(r.Pixels(), s.Frame().Pixels()))
}
