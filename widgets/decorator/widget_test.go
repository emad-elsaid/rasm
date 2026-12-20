// SPDX-License-Identifier: GPL-3.0-or-later

package decorator

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

var testRD = rasm.NewRenderer()

func TestDecorator_Measure(t *testing.T) {
	d := New(false, Opt{})
	w, h := rasm.Natural(d, testRD)
	require.Equal(t, testRD.Unit(), w)
	require.Equal(t, testRD.Unit(), h)
}
