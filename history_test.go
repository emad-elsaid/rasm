// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestHistory_Redo(t *testing.T) {
	var h *rasm.History

	var changes []bool

	box := rasm.Init(&checkbox.Checkbox{
		Label: text.Text{String: "Option"},
		OnChange: func(checked bool) {
			changes = append(changes, checked)
			if len(changes) == 1 || len(changes) >= 5 {
				return
			}

			if checked {
				require.False(t, h.Undo())
			} else {
				require.False(t, h.Redo())
			}
		},
	})
	s := coretest.New(box, 100, 30)

	defer s.Close()

	h = &s.Ctx.History
	s.Click(10, 10, 0)
	require.True(t, h.Undo())
	require.Equal(t, []bool{true, false}, changes)
	require.True(t, h.Redo())
	require.Equal(t, []bool{true, false, true}, changes)
}
