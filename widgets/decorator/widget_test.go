// SPDX-License-Identifier: GPL-3.0-or-later

package decorator

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestDecorator_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	d := New(false, Opt{})
	w, h := rasm.Natural(d, rd)
	require.InDelta(t, rd.Unit(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
}
