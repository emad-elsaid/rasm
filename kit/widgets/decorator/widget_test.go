// SPDX-License-Identifier: GPL-3.0-or-later

package decorator

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func TestDecorator_Measure(t *testing.T) {
	d := New(false, Opt{})
	w, h := kit.Natural(d, testRD)
	require.Equal(t, testRD.Unit(), w)
	require.Equal(t, testRD.Unit(), h)
}
