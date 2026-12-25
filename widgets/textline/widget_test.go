// SPDX-License-Identifier: GPL-3.0-or-later

package textline

import (
	"testing"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestTextLine_Measure(t *testing.T) {
	w := New("Save")
	s := coretest.New(w, 240, 100)

	defer s.Close()

	width, height := w.Measure(s.Ctx.RD)
	require.Positive(t, width)
	require.InDelta(t, s.Ctx.RD.LineHeight(), height, 0.01)
	w.SetText("Save the current document")

	longer, _ := w.Measure(s.Ctx.RD)
	require.Greater(t, longer, width)
}
