// SPDX-License-Identifier: GPL-3.0-or-later

package rows_test

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/stretchr/testify/require"
)

func TestEditable_BeginRename(t *testing.T) {
	w := rasm.Init(&list.List{Items: []string{strings.Repeat("abcdefghij", 6)}})
	w.BeginRename(0)

	s := coretest.New(w, 100, 100)

	defer s.Close()

	require.True(t, w.Ime().CaretValid)
	require.Positive(t, w.Edit.Scroll)

	scroll := w.Edit.Scroll

	s.Frame()
	require.InDelta(t, scroll, w.Edit.Scroll, 1e-6)
}
